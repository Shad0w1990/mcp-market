package fundamentals

import (
	"errors"
	"fmt"
	"sort"
	"sync"
)

// Store defines the storage and Point-in-Time retrieval contract for fundamental reports.
type Store interface {
	SaveReport(report *ParsedReport) (int64, error)
	GetReport(tracingNo int64) (*ParsedReport, error)
	GetLatestAvailableReport(symbol string, asOfDate string) (*ParsedReport, error)
	ListReports(symbol string) ([]*ParsedReport, error)
	GetQualityFlags(reportID int64) ([]QualityFlag, error)
}

// MemoryStore provides a thread-safe in-memory implementation of Store.
type MemoryStore struct {
	mu           sync.RWMutex
	nextID       int64
	reports      map[int64]*ParsedReport       // id -> report
	byTracing    map[int64]*ParsedReport       // tracingNo -> report
	bySymbol     map[string][]*ParsedReport    // symbol -> slice of reports sorted by publish datetime
	qualityFlags map[int64][]QualityFlag       // reportID -> flags
}

// NewMemoryStore initializes a new MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		nextID:       1,
		reports:      make(map[int64]*ParsedReport),
		byTracing:    make(map[int64]*ParsedReport),
		bySymbol:     make(map[string][]*ParsedReport),
		qualityFlags: make(map[int64][]QualityFlag),
	}
}

// SaveReport stores or updates a ParsedReport and its quality flags.
func (s *MemoryStore) SaveReport(report *ParsedReport) (int64, error) {
	if report == nil || report.Metadata.TracingNo <= 0 {
		return 0, errors.New("cannot save nil or invalid report")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	id := report.Metadata.ID
	if id <= 0 {
		if existing, ok := s.byTracing[report.Metadata.TracingNo]; ok {
			id = existing.Metadata.ID
		} else {
			id = s.nextID
			s.nextID++
		}
		report.Metadata.ID = id
	}

	// Update items reportID
	for i := range report.Items {
		report.Items[i].ReportID = id
	}
	for i := range report.QualityFlags {
		report.QualityFlags[i].ReportID = id
	}

	s.reports[id] = report
	s.byTracing[report.Metadata.TracingNo] = report
	s.qualityFlags[id] = report.QualityFlags

	sym := report.Metadata.Symbol
	existingList := s.bySymbol[sym]
	found := false
	for i, r := range existingList {
		if r.Metadata.ID == id {
			existingList[i] = report
			found = true
			break
		}
	}
	if !found {
		existingList = append(existingList, report)
	}

	// Sort chronologically by PublishDateTime
	sort.Slice(existingList, func(i, j int) bool {
		return existingList[i].Metadata.PublishDateTime < existingList[j].Metadata.PublishDateTime
	})
	s.bySymbol[sym] = existingList

	return id, nil
}

// GetReport retrieves a report by its unique Codal tracing number.
func (s *MemoryStore) GetReport(tracingNo int64) (*ParsedReport, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	r, ok := s.byTracing[tracingNo]
	if !ok {
		return nil, fmt.Errorf("report not found for TracingNo: %d", tracingNo)
	}
	return r, nil
}

// GetLatestAvailableReport implements Point-in-Time retrieval.
// Finds the latest valid report published on or strictly before asOfDate (YYYY/MM/DD or YYYY-MM-DD).
func (s *MemoryStore) GetLatestAvailableReport(symbol string, asOfDate string) (*ParsedReport, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	list, ok := s.bySymbol[symbol]
	if !ok || len(list) == 0 {
		return nil, fmt.Errorf("no reports found for symbol: %s", symbol)
	}

	var latest *ParsedReport
	for _, r := range list {
		// Only consider valid reports without blocking errors
		if !r.IsValid {
			continue
		}
		// Compare date prefix of publish datetime
		pubDate := r.Metadata.PublishDateTime
		if len(pubDate) >= 10 {
			pubDate = pubDate[:10]
		}
		if pubDate <= asOfDate {
			latest = r
		}
	}

	if latest == nil {
		return nil, fmt.Errorf("no Point-in-Time report available for %s as of %s", symbol, asOfDate)
	}
	return latest, nil
}

// ListReports returns all stored reports for a symbol.
func (s *MemoryStore) ListReports(symbol string) ([]*ParsedReport, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	list := s.bySymbol[symbol]
	out := make([]*ParsedReport, len(list))
	copy(out, list)
	return out, nil
}

// GetQualityFlags returns the auditing quality flags recorded for a report.
func (s *MemoryStore) GetQualityFlags(reportID int64) ([]QualityFlag, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	flags := s.qualityFlags[reportID]
	out := make([]QualityFlag, len(flags))
	copy(out, flags)
	return out, nil
}
