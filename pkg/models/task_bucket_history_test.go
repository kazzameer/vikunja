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
	"testing"

	"code.vikunja.io/api/pkg/db"
	"code.vikunja.io/api/pkg/user"
	"github.com/stretchr/testify/require"
)

func TestTaskBucketHistory(t *testing.T) {
	u := &user.User{ID: 1}
	t.Run("rejects inaccessible boards before paging and preserves repeated moves", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		h := &TaskBucketHistory{TaskID: 1}
		can, _, err := h.CanRead(s, u)
		require.NoError(t, err)
		require.True(t, can)
		can, _, _ = h.CanRead(s, &user.User{ID: 15})
		require.False(t, can)

		move := &TaskBucket{TaskID: 1, ProjectID: 1, ProjectViewID: 4, BucketID: 2}
		require.Error(t, move.Update(s, u)) // already full
		for _, destination := range []int64{1, 3, 3, 1, 3} {
			move.BucketID = destination
			require.NoError(t, move.Update(s, u))
		}
		_, err = s.Insert(&TaskBucketHistory{TaskID: 1, ProjectID: 20, ViewTitle: "private"}, &TaskBucketHistory{TaskID: 1, ProjectID: -2000, ViewTitle: "private filter"})
		require.NoError(t, err)
		for i, reason := range []string{"done", "reopen", "done"} {
			result, count, total, err := h.ReadAll(s, u, "", i+1, 1)
			require.NoError(t, err)
			require.EqualValues(t, 3, total)
			require.Equal(t, 1, count)
			row := result.([]*TaskBucketHistory)[0]
			require.Equal(t, reason, row.Reason)
			require.Equal(t, "Kanban", row.ViewTitle)
			require.NotEmpty(t, row.ActorName)
			require.False(t, row.CreatedAt.IsZero())
			if reason == "done" {
				require.Equal(t, "testbucket1", row.FromTitle)
				require.Equal(t, "testbucket3", row.ToTitle)
			} else {
				require.Equal(t, "testbucket3", row.FromTitle)
				require.Equal(t, "testbucket1", row.ToTitle)
			}
		}
		require.NoError(t, s.Rollback())
		check := db.NewSession()
		defer check.Close()
		n, err := check.Where("task_id = ?", 1).Count(&TaskBucketHistory{})
		require.NoError(t, err)
		require.Zero(t, n)
	})
	t.Run("deleting a bucket moves every task and preserves the deleted name", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		bucket := &Bucket{ID: 2, ProjectID: 1, ProjectViewID: 4}
		require.NoError(t, bucket.Delete(s, u))
		var moves []TaskBucketHistory
		require.NoError(t, s.Where("from_bucket_id = ?", 2).Find(&moves))
		require.Len(t, moves, 3)
		for _, m := range moves {
			require.Equal(t, "testbucket2", m.FromTitle)
			require.EqualValues(t, 1, m.ToBucketID)
			require.Equal(t, "bucket_deleted", m.Reason)
		}
	})
	t.Run("deleting the default bucket never moves back into it", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		b := &Bucket{ID: 1, ProjectID: 1, ProjectViewID: 4}
		require.NoError(t, b.Delete(s, u))
		var placement TaskBucket
		ok, err := s.Where("task_id = 1 AND project_view_id = 4").Get(&placement)
		require.NoError(t, err)
		require.True(t, ok)
		require.EqualValues(t, 2, placement.BucketID)
		var row TaskBucketHistory
		ok, err = s.Where("task_id=1 AND project_view_id=4").Get(&row)
		require.NoError(t, err)
		require.True(t, ok)
		require.Equal(t, placement.BucketID, row.ToBucketID)
	})
	t.Run("one change per board with its own previous bucket", func(t *testing.T) {
		db.LoadAndAssertFixtures(t)
		s := db.NewSession()
		defer s.Close()
		view := &ProjectView{ProjectID: 1, Title: "Other board", ViewKind: ProjectViewKindKanban, BucketConfigurationMode: BucketConfigurationModeManual}
		require.NoError(t, view.Create(s, u))
		move := &TaskBucket{TaskID: 1, ProjectViewID: 4, ProjectID: 1, BucketID: 3}
		require.NoError(t, move.Update(s, u))
		var rows []*TaskBucketHistory
		require.NoError(t, s.Where("task_id = ? AND reason = ?", 1, "done").Asc("project_view_id").Find(&rows))
		require.Len(t, rows, 2)
		require.EqualValues(t, 1, rows[0].FromBucketID)
		require.EqualValues(t, 3, rows[0].ToBucketID)
		require.Equal(t, view.DefaultBucketID, rows[1].FromBucketID)
		require.Equal(t, view.DoneBucketID, rows[1].ToBucketID)
		require.Equal(t, view.Title, rows[1].ViewTitle)
	})
}
