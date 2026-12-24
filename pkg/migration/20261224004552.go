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

package migration

import (
	"time"

	"src.techknowlogick.com/xormigrate"
	"xorm.io/xorm"
)

type TaskBucketHistory20261224004552 struct {
	TaskID        int64     `xorm:"bigint not null index(task_order)"`
	ID            int64     `xorm:"bigint pk autoincr index(task_order)"`
	ProjectID     int64     `xorm:"bigint not null"`
	ProjectViewID int64     `xorm:"bigint not null"`
	ViewTitle     string    `xorm:"text not null"`
	FromBucketID  int64     `xorm:"bigint not null"`
	FromTitle     string    `xorm:"text not null"`
	ToBucketID    int64     `xorm:"bigint not null"`
	ToTitle       string    `xorm:"text not null"`
	Reason        string    `xorm:"varchar(32) not null"`
	ActorType     string    `xorm:"varchar(16) not null"`
	ActorID       int64     `xorm:"bigint not null"`
	CreatedAt     time.Time `xorm:"created not null"`
}

func (TaskBucketHistory20261224004552) TableName() string {
	return "task_bucket_history"
}

func init() {
	migrations = append(migrations, &xormigrate.Migration{
		ID:          "20261224004552",
		Description: "Record bucket changes and snapshot existing manual placements",
		Migrate: func(tx *xorm.Engine) error {
			if err := tx.Sync(new(TaskBucketHistory20261224004552)); err != nil { //nolint:forbidigo // New table with its full index definition.
				return err
			}
			history := tx.TableName(new(TaskBucketHistory20261224004552), true)
			// One atomic snapshot. A retry after DDL commit must not duplicate existing rows.
			_, err := tx.Exec(`INSERT INTO `+history+`
				(task_id, project_id, project_view_id, view_title, from_bucket_id, from_title, to_bucket_id, to_title, reason, actor_type, actor_id, created_at)
				SELECT t.task_id, v.project_id, v.id, v.title, 0, '', b.id, b.title, 'baseline', 'system', 0, ?
				FROM `+tx.TableName("task_buckets", true)+` t
				JOIN `+tx.TableName("project_views", true)+` v ON v.id = t.project_view_id AND v.bucket_configuration_mode = 1
				JOIN `+tx.TableName("buckets", true)+` b ON b.id = t.bucket_id AND b.project_view_id = v.id
				LEFT JOIN `+history+` h ON h.task_id = t.task_id AND h.project_view_id = v.id
				WHERE h.id IS NULL`, time.Now().UTC())
			return err
		},
		Rollback: func(tx *xorm.Engine) error {
			return tx.DropTables(new(TaskBucketHistory20261224004552))
		},
	})
}
