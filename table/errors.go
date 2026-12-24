// Licensed to the Apache Software Foundation (ASF) under one
// or more contributor license agreements.  See the NOTICE file
// distributed with this work for additional information
// regarding copyright ownership.  The ASF licenses this file
// to you under the Apache License, Version 2.0 (the
// "License"); you may not use this file except in compliance
// with the License.  You may obtain a copy of the License at
//
//   http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.

package table

import (
	"errors"
	"fmt"

	"github.com/apache/iceberg-go"
)

// ErrChangelogBufferLimit indicates that one snapshot's changes exceed a
// normalization buffer limit. No changes from that snapshot have been emitted.
var ErrChangelogBufferLimit = errors.New("changelog normalization buffer limit exceeded")

// ErrInvalidIsolationLevel is returned when a configured isolation level
// value is invalid. It is terminal for the current commit attempt and does
// not wrap ErrCommitFailed, so config errors are not retried as conflicts.
var ErrInvalidIsolationLevel = errors.New("invalid isolation level")

// ErrCommitDiverged is returned when the committer's base snapshot is
// no longer on the branch, so conflict validation cannot enumerate
// concurrent snapshots. The committer must refresh and rebuild their
// commit from the new base — naive retry would fail identically.
//
// Unlike ErrConflictingDataFiles and ErrConflictingDeleteFiles,
// ErrCommitDiverged does NOT wrap ErrCommitFailed: it is terminal for
// the current attempt. This mirrors Java's ValidationException, which
// the SnapshotProducer retry machinery does not catch.
var ErrCommitDiverged = errors.New("commit diverged: base snapshot is no longer on the branch")

// ErrConflictingDataFiles is returned when a concurrent commit added data
// files that satisfy the committer's conflict filter. It wraps ErrCommitFailed:
// a new transaction built from a reloaded table may succeed.
var ErrConflictingDataFiles = fmt.Errorf("%w: concurrent data files added", ErrCommitFailed)

// ErrDuplicateDataFiles is returned when a RowDelta adds the same data file
// path twice or when a retry finds a concurrent addition of that path still
// live. It does not wrap ErrCommitFailed: refreshing the table alone cannot
// resolve a collision. The caller must use a different data file path.
var ErrDuplicateDataFiles = errors.New("duplicate data file path")

// ErrConflictingDeleteFiles is returned when a concurrent commit added
// delete files that could mask rows the committer is writing or replacing.
// It wraps ErrCommitFailed: a new transaction built from a reloaded table
// may succeed.
var ErrConflictingDeleteFiles = fmt.Errorf("%w: concurrent delete files added", ErrCommitFailed)

// ErrDataFilesMissing is returned when data files the committer
// explicitly references (e.g. the target of a position delete) are
// not live, for example because a concurrent commit removed them or an
// operation staged earlier in the same transaction did. The same delete
// can never apply, so retrying it cannot succeed: the caller must
// rebuild the delete against the current table.
//
// Like ErrCommitDiverged, it does NOT wrap ErrCommitFailed, and when
// Transaction.Commit fails with it the error also matches
// ErrTransactionUnusable. This mirrors Java's ValidationException,
// which the SnapshotProducer retry machinery does not catch.
var ErrDataFilesMissing = errors.New("referenced data files missing")

var ErrAmbiguousEqualityColumn = errors.New("equality delete column is ambiguous")

// ErrConflictingEqualityDeleteMetadata indicates incompatible metadata for one delete-file path.
var ErrConflictingEqualityDeleteMetadata = errors.New("conflicting equality delete metadata")

var ErrEmptyEqualityFieldIDs = errors.New("equality field IDs must not be empty")

var (
	ErrInvalidMetadataFormatVersion = errors.New("invalid or missing format-version in table metadata")
	ErrInvalidMetadata              = errors.New("invalid metadata")
	ErrPartitionSpecNotFound        = errors.New("partition spec not found")
)

type ErrIncompatibleSchema struct {
	fields        []IncompatibleField
	formatVersion int
}

var ErrInvalidRefType = errors.New("invalid snapshot ref type, should be 'branch' or 'tag'")

var ErrInvalidRequirement = errors.New("invalid requirement")

type requirementError struct{ msg string }

// ErrWriterClosed is returned when records are added to a writer after its
// streaming goroutine has already stopped.
var ErrWriterClosed = errors.New("writer is closed")

var (
	ErrInvalidOperation  = errors.New("invalid operation value")
	ErrMissingOperation  = errors.New("missing operation key")
	ErrInvalidRowLineage = errors.New("invalid row lineage")
)

var (
	ErrInvalidSortOrderID   = errors.New("invalid sort order ID")
	ErrInvalidSortSourceID  = errors.New("invalid sort source ID")
	ErrInvalidTransform     = errors.New("invalid transform, must be a valid transform string or a transform object")
	ErrInvalidSortDirection = errors.New("invalid sort direction, must be 'asc' or 'desc'")
	ErrInvalidNullOrder     = errors.New("invalid null order, must be 'nulls-first' or 'nulls-last'")
)

// ErrCommitFailed means a concurrent change caused the failure. A new
// transaction built from a reloaded table may succeed. Catalogs return it
// when a commit loses to a concurrent modification (e.g. HTTP 409 Conflict
// from the REST catalog, or a commit requirement that no longer holds), and
// catalog implementations should wrap it so callers can detect conflicts
// with errors.Is(err, table.ErrCommitFailed). Calling Transaction.Commit
// again retries the conflict unless the error also matches
// ErrTransactionUnusable.
//
// After refresh, these failures match ErrCommitFailed: a stale requirement,
// a validator conflict, a deleted commit branch, or a replanned expiry that
// changes whether a non-main commit branch is removed.
//
// These failures do not: a commit branch that became a tag, a replaced table,
// a diverged base snapshot, files to rewrite that a concurrent commit removed,
// disabled GC for snapshot expiry, or a staged update that cannot apply after
// refresh without a conflict reported by the metadata builder.
// An ErrCommitFailed retry loop stops on these failures. ErrDataFilesMissing,
// returned on any attempt when a delete references data files that are
// missing, does not match either.
var ErrCommitFailed = errors.New("commit failed, refresh and try again")

// ErrCommitRejected means the catalog rejected a commit without writing
// anything. It is the Go equivalent of Java's CleanableFailure.
// Unlike Java, the REST catalog treats every 400 commit response as a
// rejection, including one with error type IllegalArgumentException, since the
// server rejected the request either way.
//
// Transaction.Commit does not retry it. A later Commit refreshes and tries
// again, returning ErrTransactionUnusable if a staged update cannot apply
// to the refreshed table.
// Staged files are retained. Files created during retries are deleted unless
// the transaction can reuse them. Errors that also match ErrCommitFailed
// are treated as conflicts.
var ErrCommitRejected = errors.New("commit rejected")

// ErrTransactionUnusable means this transaction can't be committed again,
// because after a refresh the commit fails a check that every later attempt
// would fail too. An error can match both ErrTransactionUnusable and
// ErrCommitFailed, in which case a new transaction built from a reloaded
// table may still succeed. The checks are a requirement the retry loop does
// not rebase (a pinned ref, the schema, partition spec or sort order, or a
// non-replayable commit whose branch has moved), a validator conflict with a
// concurrent commit, a diverged base snapshot, files to rewrite that a
// concurrent commit removed, a commit branch that became a tag or was
// deleted, a replaced table, or a staged update that cannot apply after
// refresh. With snapshot expiry, they also include disabled GC and replanning
// that changes whether a commit branch other than main is removed. Only the
// commit branch's head assertion is rebased. A staged update that cannot
// apply keeps the builder's error as its cause. Transaction.Commit also
// returns it, on any attempt, when a delete references data files that are
// missing (ErrDataFilesMissing), or when a RowDelta, AddDataFiles or
// AddDataFilesByPath retry detects a duplicate live data file path
// (ErrDuplicateDataFiles).
var ErrTransactionUnusable = errors.New("transaction cannot be committed again")

// ErrWriteIORequired is returned by write paths when the table's file system
// does not implement io.WriteFileIO. Commit retries also fail fast on this
// condition because manifest-list rebuilds need write access; skipping that
// rebuild can reintroduce stale-parent data loss. Callers should use
// errors.Is(err, ErrWriteIORequired) to detect the precise condition, or
// errors.Is(err, iceberg.ErrNotImplemented) for compatibility with older
// WriteRecords behavior.
var ErrWriteIORequired = fmt.Errorf("%w: file system does not implement WriteFileIO", iceberg.ErrNotImplemented)

// ErrSnapshotNotFound is returned (wrapped) by metadata lookups when a
// snapshot ID does not exist in the table's snapshot list. Tests pin meaning
// via errors.Is(err, ErrSnapshotNotFound).
var ErrSnapshotNotFound = errors.New("snapshot not found")

// commitStateUnknownError marks a CommitTable failure after which the catalog
// may have accepted the commit. Every other doCommit failure committed
// nothing.
type commitStateUnknownError struct{ err error }
