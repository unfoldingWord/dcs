// Copyright 2023 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package cron

import (
	"context"
	"time"

	repo_model "gitea.dev/models/repo"
	user_model "gitea.dev/models/user"
	convert2sb_service "gitea.dev/services/convert2sb"
	metadata_service "gitea.dev/services/door43metadata"
	sbarchiver_service "gitea.dev/services/repository/sbarchiver"
)

func registerUpdateDoor43MetadataTask() {
	RegisterTaskFatal("update_metadata", &BaseConfig{
		Enabled:    true,
		RunAtStart: false,
		Schedule:   "@every 72h",
	}, func(ctx context.Context, _ *user_model.User, _ *BaseConfig) error {
		_, err := metadata_service.UpdateDoor43Metadata(ctx, repo_model.ReposForMetadataOptions{})
		return err
	})
}

func registerUpdateUserMetadataTask() {
	RegisterTaskFatal("update_user_metadata", &BaseConfig{
		Enabled:    true,
		RunAtStart: false,
		Schedule:   "@every 72h",
	}, func(ctx context.Context, _ *user_model.User, _ *BaseConfig) error {
		return metadata_service.UpdateUserMetadata(ctx)
	})
}

func registerLoadMetadataSchemasTask() {
	RegisterTaskFatal("load_schemas", &BaseConfig{
		Enabled:    true,
		RunAtStart: true,
		Schedule:   "@every 72h",
	}, func(ctx context.Context, _ *user_model.User, _ *BaseConfig) error {
		return metadata_service.LoadMetadataSchemas(ctx)
	})
}

func registerConvert2SBTask() {
	RegisterTaskFatal("convert2sb", &BaseConfig{
		Enabled:    true,
		RunAtStart: false,
		Schedule:   "@every 72h",
	}, func(ctx context.Context, _ *user_model.User, _ *BaseConfig) error {
		return convert2sb_service.Convert2SBAllRepos(ctx)
	})
}

// The two archive cleanup tasks below are kept, with their upstream names and defaults, for the SB
// archives that sbarchiver caches after upstream removed them with its repo archives (go-gitea/gitea#40284).

func registerArchiveCleanup() {
	RegisterTaskFatal("archive_cleanup", &OlderThanConfig{
		BaseConfig: BaseConfig{
			Enabled:    true,
			RunAtStart: true,
			Schedule:   "@midnight",
		},
		OlderThan: 24 * time.Hour,
	}, func(ctx context.Context, _ *user_model.User, config *OlderThanConfig) error {
		return sbarchiver_service.DeleteOldRepositoryArchives(ctx, config.OlderThan)
	})
}

func registerDeleteRepositoryArchives() {
	RegisterTaskFatal("delete_repo_archives", &BaseConfig{
		Enabled:    false,
		RunAtStart: false,
		Schedule:   "@annually",
	}, func(ctx context.Context, _ *user_model.User, _ *BaseConfig) error {
		return sbarchiver_service.DeleteRepositoryArchives(ctx)
	})
}
