// Copyright 2026 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package convert2sb

import (
	"testing"

	"gitea.dev/models/door43metadata"
	repo_model "gitea.dev/models/repo"
	"gitea.dev/models/unittest"
	"gitea.dev/modules/setting"
	"gitea.dev/modules/test"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRepoQualifiesForConversion(t *testing.T) {
	require.NoError(t, unittest.PrepareTestDatabase())
	ctx := t.Context()

	// The fixtures link repo1 to "golang" in repo_topic but leave its repository.topics column
	// empty, as a topic linked by SQL rather than through Gitea does
	repo := unittest.AssertExistsAndLoadBean(t, &repo_model.Repository{ID: 1})
	require.Empty(t, repo.Topics)
	require.NoError(t, repo_model.InsertDoor43Metadata(ctx, &repo_model.Door43Metadata{
		RepoID: 1, Ref: "master", RefType: "branch", CommitSHA: "0000000000000000000000000000000000000001",
		MetadataType: "rc", Stage: door43metadata.StageLatest, IsLatestForStage: true,
	}))

	qualifies := func(topics ...string) bool {
		t.Helper()
		defer test.MockVariableValue(&setting.DCS.Convert2SBTopics, topics)()
		ok, err := RepoQualifiesForConversion(ctx, repo)
		require.NoError(t, err)
		return ok
	}
	assert.True(t, qualifies("pushing2sb", "GoLang"), "any one topic qualifies, whatever its case")
	assert.False(t, qualifies("pushing2sb"))
}
