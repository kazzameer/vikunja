// Vikunja is a to-do list application to facilitate your life.
// Copyright 2018-present Vikunja and contributors. All rights reserved.
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package models

import (
	"slices"
	"time"

	"code.vikunja.io/api/pkg/user"
	"code.vikunja.io/api/pkg/web"

	"xorm.io/builder"
	"xorm.io/xorm"
)

// TaskBucketHistory records one committed change of placement on one board.
type TaskBucketHistory struct {
	TaskID        int64     `xorm:"bigint not null index(task_order)" json:"task_id" doc:"Task whose placement changed."`
	ID            int64     `xorm:"bigint pk autoincr index(task_order)" json:"id" doc:"Monotonic event id, including moves in the same second."`
	ProjectID     int64     `xorm:"bigint not null" json:"project_id" doc:"Project or saved filter owning the board at the time."`
	ProjectViewID int64     `xorm:"bigint not null" json:"project_view_id" doc:"Board where the change took place."`
	ViewTitle     string    `xorm:"text not null" json:"view_title" doc:"Board name at the time of the change."`
	FromBucketID  int64     `xorm:"bigint not null" json:"from_bucket_id" doc:"Previous bucket, or zero for an initial placement."`
	FromTitle     string    `xorm:"text not null" json:"from_title" doc:"Previous bucket name before any later renames."`
	ToBucketID    int64     `xorm:"bigint not null" json:"to_bucket_id" doc:"Actual destination, or zero when leaving the board."`
	ToTitle       string    `xorm:"text not null" json:"to_title" doc:"Destination name at the time of the change."`
	Reason        string    `xorm:"varchar(32) not null" json:"reason" doc:"Cause of the placement. A baseline is an observation, not a move."`
	ActorType     string    `xorm:"varchar(16) not null" json:"actor_type" doc:"user, link or system."`
	ActorID       int64     `xorm:"bigint not null" json:"-"`
	ActorName     string    `xorm:"-" json:"actor_name" doc:"Current display name if the account still exists."`
	CreatedAt     time.Time `xorm:"created not null" json:"created_at" doc:"Time the change was recorded."`

	web.CRUDable    `xorm:"-" json:"-"`
	web.Permissions `xorm:"-" json:"-"`
}

func (*TaskBucketHistory) TableName() string { return "task_bucket_history" }

func (h *TaskBucketHistory) CanRead(s *xorm.Session, a web.Auth) (bool, int, error) {
	return (&Task{ID: h.TaskID}).CanRead(s, a)
}

func (h *TaskBucketHistory) ReadAll(s *xorm.Session, a web.Auth, _ string, page, perPage int) (any, int, int64, error) {
	ok, _, err := h.CanRead(s, a)
	if err != nil {
		return nil, 0, 0, err
	}
	if !ok {
		return nil, 0, 0, ErrGenericForbidden{}
	}

	// A task can move between projects and appear in someone else's private filters.
	visible, err := accessibleProjectIDsCond(s, a, "project_id")
	if err != nil {
		return nil, 0, 0, err
	}
	if _, share := a.(*LinkSharing); !share {
		visible = builder.Or(visible, builder.Expr("EXISTS (SELECT 1 FROM saved_filters sf WHERE sf.owner_id = ? AND sf.id = -task_bucket_history.project_id - 1)", a.GetID()))
	}
	rows := []*TaskBucketHistory{}
	limit, start := getLimitFromPageIndex(page, perPage)
	total, err := s.Where("task_id = ?", h.TaskID).And(visible).Desc("id").Limit(limit, start).FindAndCount(&rows)
	if err != nil {
		return nil, 0, 0, err
	}
	ids := []int64{}
	for _, row := range rows {
		if row.ActorID > 0 {
			ids = append(ids, row.ActorID)
		}
	}
	if len(ids) > 0 {
		users, err := user.GetUsersByIDs(s, ids)
		if err != nil {
			return nil, 0, 0, err
		}
		for _, row := range rows {
			if u := users[row.ActorID]; u != nil {
				row.ActorName = u.GetName()
			}
		}
	}
	return rows, len(rows), total, nil
}

// Resolve titles in batches before any bucket or view is removed.
func recordBucketChanges(s *xorm.Session, a web.Auth, reason string, changes []*TaskBucketHistory) error {
	for batch := range slices.Chunk(changes, 50) {
		viewIDs, bucketIDs := []int64{}, []int64{}
		for _, c := range batch {
			viewIDs = append(viewIDs, c.ProjectViewID)
			bucketIDs = append(bucketIDs, c.FromBucketID, c.ToBucketID)
		}
		views := map[int64]*ProjectView{}
		buckets := map[int64]*Bucket{}
		if err := s.In("id", viewIDs).Cols("id", "project_id", "title", "bucket_configuration_mode").Find(&views); err != nil {
			return err
		}
		if err := s.In("id", bucketIDs).Cols("id", "title").Find(&buckets); err != nil {
			return err
		}
		events := make([]*TaskBucketHistory, 0, len(batch))
		for _, c := range batch {
			view := views[c.ProjectViewID]
			if view == nil || view.BucketConfigurationMode != BucketConfigurationModeManual || c.FromBucketID == c.ToBucketID {
				continue
			}
			c.ProjectID, c.ViewTitle, c.Reason = view.ProjectID, view.Title, reason
			if from := buckets[c.FromBucketID]; from != nil {
				c.FromTitle = from.Title
			}
			if to := buckets[c.ToBucketID]; to != nil {
				c.ToTitle = to.Title
			}
			switch a.(type) {
			case nil:
				c.ActorType = "system"
			case *LinkSharing:
				c.ActorType = "link"
			default:
				c.ActorType = "user"
				c.ActorID = a.GetID()
			}
			events = append(events, c)
		}
		if len(events) > 0 {
			if _, err := s.Insert(events); err != nil {
				return err
			}
		}
	}
	return nil
}

func recordPlacements(s *xorm.Session, a web.Auth, reason string, placements []*TaskBucket) error {
	changes := make([]*TaskBucketHistory, 0, len(placements))
	for _, b := range placements {
		changes = append(changes, &TaskBucketHistory{TaskID: b.TaskID, ProjectViewID: b.ProjectViewID, ToBucketID: b.BucketID})
	}
	return recordBucketChanges(s, a, reason, changes)
}

// Capture departures while the original board, bucket and task associations still exist.
func recordBucketDepartures(s *xorm.Session, a web.Auth, reason string, cond builder.Cond, destination int64) error {
	var placements []*TaskBucket
	if err := s.Where(cond).Find(&placements); err != nil {
		return err
	}
	changes := make([]*TaskBucketHistory, 0, len(placements))
	for _, b := range placements {
		changes = append(changes, &TaskBucketHistory{TaskID: b.TaskID, ProjectViewID: b.ProjectViewID, FromBucketID: b.BucketID, ToBucketID: destination})
	}
	return recordBucketChanges(s, a, reason, changes)
}

// Secondary boards and saved filters synchronize without running task side effects again.
func (b *TaskBucket) moveWithHistory(s *xorm.Session, a web.Auth, reason string) error {
	var old TaskBucket
	if _, err := s.Where("task_id = ? AND project_view_id = ?", b.TaskID, b.ProjectViewID).Get(&old); err != nil {
		return err
	}
	if old.BucketID == b.BucketID {
		return nil
	}
	return b.upsert(s, a, old.BucketID, reason)
}

func (t *Task) bucketChangeReason() string {
	switch {
	case t.isRepeating():
		return "repeat"
	case t.Done:
		return "done"
	default:
		return "reopen"
	}
}

// FinalizeImportedBucketHistory replaces temporary placements for newly created tasks
// before the import transaction becomes visible to readers.
func FinalizeImportedBucketHistory(s *xorm.Session, a web.Auth, tasks []*Task) error {
	for batch := range slices.Chunk(tasks, 100) {
		ids := make([]int64, 0, len(batch))
		for _, task := range batch {
			ids = append(ids, task.ID)
		}
		if _, err := s.In("task_id", ids).Delete(&TaskBucketHistory{}); err != nil {
			return err
		}
		var placements []*TaskBucket
		if err := s.In("task_id", ids).Find(&placements); err != nil {
			return err
		}
		if err := recordPlacements(s, a, "import", placements); err != nil {
			return err
		}
	}
	return nil
}
