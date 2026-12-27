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
	"slices"
	"testing"

	"code.vikunja.io/api/pkg/db"

	"github.com/stretchr/testify/require"
	"src.techknowlogick.com/xormigrate"
)

func TestTaskBucketHistoryMigration(t *testing.T) {
	x, err := db.CreateTestEngine()
	require.NoError(t, err)
	tables := []any{"task_bucket_history", "task_buckets", "buckets", "project_views"}
	require.NoError(t, x.DropTables(tables...))
	t.Cleanup(func() { require.NoError(t, x.DropTables(tables...)) })
	for _, sql := range []string{
		"CREATE TABLE task_buckets (task_id bigint, project_view_id bigint, bucket_id bigint)",
		"CREATE TABLE buckets (id bigint, project_view_id bigint, title text)",
		"CREATE TABLE project_views (id bigint, project_id bigint, title text, bucket_configuration_mode int)",
		"INSERT INTO project_views VALUES (1, 7, 'Manual', 1), (2, 7, 'Computed', 2)",
		"INSERT INTO buckets VALUES (10, 1, 'Review'), (11, 2, 'Computed')",
		"INSERT INTO task_buckets VALUES (8, 1, 10), (8, 2, 11)",
	} {
		_, err = x.Exec(sql)
		require.NoError(t, err)
	}
	i := slices.IndexFunc(migrations, func(m *xormigrate.Migration) bool { return m.ID == "20261224004552" })
	require.NotEqual(t, -1, i)
	for range 2 {
		require.NoError(t, migrations[i].Migrate(x))
	}
	var rows []TaskBucketHistory20261224004552
	require.NoError(t, x.Find(&rows))
	require.Len(t, rows, 1)
	require.EqualValues(t, 8, rows[0].TaskID)
	require.Equal(t, "baseline", rows[0].Reason)
	require.Equal(t, "Review", rows[0].ToTitle)
	require.NotZero(t, rows[0].CreatedAt)
}
