/*
Copyright © contributors to CloudNativePG, established as
CloudNativePG a Series of LF Projects, LLC.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.

SPDX-License-Identifier: Apache-2.0
*/

// Package histdebug contains TEMPORARY debug instrumentation used to pinpoint
// why a timeline history file (0000000N.history) created during a
// bootstrap.recovery ends up marked ".done" in pg_wal/archive_status without
// ever being uploaded to the object store.
//
// Every log line emitted here is prefixed with "HISTDEBUG" so the whole
// investigation can be pulled with a single Loki filter (|= "HISTDEBUG").
//
// This package lives on its own (rather than inside pkg/management/postgres/archiver
// as originally planned) because the archiver package transitively imports
// pkg/management/postgres (via the webserver client), so the restore/instance
// flows in package postgres cannot import archiver without creating an import
// cycle. This leaf package only depends on the standard library and the
// machinery logger, so it can be imported from every lifecycle boundary and
// deleted wholesale once the investigation is over.
package histdebug

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/cloudnative-pg/machinery/pkg/log"
)

// LogArchiveStatusSnapshot logs the current contents of pg_wal/archive_status,
// highlighting timeline-history markers, to pinpoint when a .ready becomes .done
// without being uploaded. TEMPORARY DEBUG INSTRUMENTATION (HISTDEBUG).
func LogArchiveStatusSnapshot(ctx context.Context, pgData, phase string) {
	contextLogger := log.FromContext(ctx)
	dir := filepath.Join(pgData, "pg_wal", "archive_status")
	entries, err := os.ReadDir(dir)
	if err != nil {
		contextLogger.Info("HISTDEBUG archive_status snapshot failed",
			"phase", phase, "dir", dir, "err", err.Error())
		return
	}
	type item struct {
		Name  string `json:"name"`
		MTime string `json:"mtime"`
	}
	var history, ready, done []item
	for _, e := range entries {
		info, statErr := e.Info()
		mtime := ""
		if statErr == nil {
			mtime = info.ModTime().UTC().Format("2006-01-02T15:04:05.000000000Z")
		}
		it := item{Name: e.Name(), MTime: mtime}
		switch {
		case strings.Contains(e.Name(), ".history"):
			history = append(history, it)
		case strings.HasSuffix(e.Name(), ".ready"):
			ready = append(ready, it)
		case strings.HasSuffix(e.Name(), ".done"):
			done = append(done, it)
		}
	}
	contextLogger.Info("HISTDEBUG archive_status snapshot",
		"phase", phase,
		"historyMarkers", history, // the key field: shows .history.ready vs .history.done + mtime
		"readyCount", len(ready),
		"doneCount", len(done),
		"readyMarkers", ready,
	)
}

// LogHistoryFileContents logs the raw bytes of any timeline .history file found
// directly under pg_wal, so we can prove the file exists and has content
// independently of whether it was ever uploaded to the object store.
// TEMPORARY DEBUG INSTRUMENTATION (HISTDEBUG).
func LogHistoryFileContents(ctx context.Context, pgData, phase string) {
	contextLogger := log.FromContext(ctx)
	walDir := filepath.Join(pgData, "pg_wal")
	entries, err := os.ReadDir(walDir)
	if err != nil {
		contextLogger.Info("HISTDEBUG history file dump failed",
			"phase", phase, "dir", walDir, "err", err.Error())
		return
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".history") {
			continue
		}
		content, readErr := os.ReadFile(filepath.Join(walDir, e.Name()))
		if readErr != nil {
			contextLogger.Info("HISTDEBUG history file read failed",
				"phase", phase, "name", e.Name(), "err", readErr.Error())
			continue
		}
		contextLogger.Info("HISTDEBUG history file contents",
			"phase", phase,
			"name", e.Name(),
			"bytes", len(content),
			"content", string(content),
		)
	}
}
