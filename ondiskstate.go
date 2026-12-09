package delta

// This file replaces upstream's ondiskstate.go in the etlfunnel/delta-go fork.
//
// Upstream's on-disk checkpoint optimization (for tables with millions of files, where
// checkpoint generation/reading is spilled to local disk instead of held in memory) is
// implemented entirely with apache/arrow/go/v14's parquet/pqarrow package, which
// unconditionally imports arrow/go/v14/arrow/flight. That package registers a protobuf
// file literally named "Flight.proto" in the global protobuf registry at package init() —
// and so does apache/arrow-go/v18/arrow/flight, pulled in by apache/iceberg-go. Linking
// both into one process (as etlfunnel/execution's connector registry does, since it
// registers both the Iceberg and Delta connectors) panics at startup with "proto: file
// \"Flight.proto\" is already registered", unconditionally, regardless of whether any
// on-disk-optimization code path is ever exercised — Go always runs a linked package's
// init() functions.
//
// On-disk optimization is only ever enabled by a caller explicitly setting
// OptimizeCheckpointConfiguration.OnDiskOptimization = true (see setupOnDiskOptimization in
// tablestate.go); every code path below is unreachable unless a caller does that. This
// fork removes the feature's Arrow-based implementation rather than leave a real,
// deterministic startup crash in any process that also links apache/iceberg-go.
//
// If you need on-disk checkpoint optimization, use unmodified github.com/rivian/delta-go
// in a process that does not also link apache/iceberg-go (or any other consumer of
// apache/arrow-go/v18's Flight package).

import (
	"errors"
	"sync"

	"github.com/rivian/delta-go/storage"
)

// ErrArrowCheckpointReadingNotSupported is returned by every on-disk checkpoint optimization
// entry point in this fork. See the package comment above.
var ErrArrowCheckpointReadingNotSupported = errors.New("delta-go (etlfunnel fork): on-disk checkpoint optimization is not supported; it depends on apache/arrow/go/v14/parquet/pqarrow, which conflicts with apache/iceberg-go's Arrow dependency when both are linked in the same process — do not set OptimizeCheckpointConfiguration.OnDiskOptimization")

// OnDiskTableState contains information about the table state that is stored on disk.
// Every field here stays at its zero value in this fork: setupOnDiskOptimization (in
// tablestate.go) is the only place that would populate them, and it already refuses to
// enable on-disk optimization before any of this struct's fields are touched.
type OnDiskTableState struct {
	onDiskTempFiles                  []storage.Path
	concurrentUpdateMutex            *sync.Mutex
	onDiskFileCount                  int
	onDiskTombstoneCount             int
	onDiskFileCountsPerPart          []int
	onDiskTombstoneCountsPerPart     []int
	onDiskRemoveExtendedFileMetadata bool
}

func (ts *TableState) mergeOnDiskState(newTableState *TableState, maxRowsPerPart int, config *OptimizeCheckpointConfiguration, finalMerge bool) error {
	return ErrArrowCheckpointReadingNotSupported
}

func (ts *TableState) applyCheckpointConcurrently(store storage.ObjectStore, checkpointDataPaths []storage.Path, config *OptimizeCheckpointConfiguration) error {
	return ErrArrowCheckpointReadingNotSupported
}

func (ts *TableState) prepareOnDiskStateForCheckpoint(retentionTimestamp int64, config *OptimizeCheckpointConfiguration) error {
	return ErrArrowCheckpointReadingNotSupported
}

func onDiskTombstoneCheckpointRows(tableState *TableState, initialOffset int, checkpointRows *[]CheckpointEntry, config *CheckpointConfiguration) error {
	return ErrArrowCheckpointReadingNotSupported
}

func onDiskAddCheckpointRows(tableState *TableState, initialOffset int, checkpointRows *[]CheckpointEntry, config *CheckpointConfiguration) error {
	return ErrArrowCheckpointReadingNotSupported
}
