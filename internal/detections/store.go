package detections

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	HomeEnv         = "TOOLGUARD_HOME"
	dirName         = "detections"
	fileExt         = ".jsonl"
	unknown_session = "unknown-session"
	dirPerm         = 0o700
	filePerm        = 0o600

	maxRecordBytes = 1 << 20
)

var (
	ErrInvalidSessionID = errors.New("invalid session id")
	ErrNoDetections     = errors.New("no detections recorded yet")
)

var sessionIDPattern = regexp.MustCompile(`^[A-Za-z0-9-]{1,128}$`)

type Store struct {
	dir string
}

func NewStore(dir string) Store {
	return Store{dir: dir}
}

func DefaultDirectory() (string, error) {
	home := os.Getenv(HomeEnv)
	if home == "" {
		userHome, err := os.UserHomeDir()
		if err != nil {
			return "", fmt.Errorf("find home folder: %w", err)
		}
		home = filepath.Join(userHome, ".toolguard")
	}

	return filepath.Join(home, dirName), nil
}

func (s Store) Dir() string {
	return s.dir
}

func (s Store) FileNameFor(sessionID string) (string, error) {
	if sessionID == "" {
		sessionID = unknown_session
	}

	if !sessionIDPattern.MatchString(sessionID) {
		return "", fmt.Errorf("%w: %q", ErrInvalidSessionID, sessionID)
	}

	return sessionID + fileExt, nil
}

func (s Store) PathFor(sessionID string) (string, error) {
	name, err := s.FileNameFor(sessionID)
	if err != nil {
		return "", err
	}

	return filepath.Join(s.dir, name), nil
}

func (s Store) Append(sessionID string, records []Record) (string, error) {
	path, err := s.PathFor(sessionID)
	if err != nil {
		return "", err
	}

	if err := isPrivateDir(s.dir); err != nil {
		return path, err
	}

	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, filePerm)

	if err != nil {
		return path, fmt.Errorf("open detections file: %w", err)
	}
	defer f.Close()

	for _, r := range records {
		if err := writeRecord(f, r); err != nil {
			return path, err
		}
	}
	return path, nil
}
func isPrivateDir(dir string) error {
	if err := os.MkdirAll(dir, dirPerm); err != nil {
		return fmt.Errorf("create detections folder: %w", err)
	}

	if err := os.Chmod(dir, dirPerm); err != nil {
		return fmt.Errorf("secure detections folder: %w", err)
	}

	return nil
}

func writeRecord(f *os.File, r Record) error {
	line, err := json.Marshal(r)
	if err != nil {
		return fmt.Errorf("encode detection record: %w", err)
	}

	line = append(line, '\n')
	if _, err := f.Write(line); err != nil {
		return fmt.Errorf("write detection record: %w", err)
	}
	return nil
}

func (s Store) AppendRecord(sessionID string, records []Record) (string, error) {
	path, err := s.PathFor(sessionID)
	if err != nil {
		return "", err
	}
	if err := isPrivateDir(s.dir); err != nil {
		return path, err
	}

	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, filePerm)
	if err != nil {
		return path, fmt.Errorf("open detections file: %w", err)
	}
	defer f.Close()

	for _, r := range records {
		if err := writeRecord(f, r); err != nil {
			return path, err
		}
	}

	return path, nil
}

// Read returns every record for a session, in the order written.
func (s Store) Read(sessionID string) ([]Record, error) {
	path, err := s.PathFor(sessionID)
	if err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("%w for session %s", ErrNoDetections, sessionID)
	}
	if err != nil {
		return nil, fmt.Errorf("open detections file: %w", err)
	}
	defer f.Close()
	return readRecords(f, path)
}

func readRecords(f *os.File, path string) ([]Record, error) {
	records := make([]Record, 0)
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 0, 64*1024), maxRecordBytes)
	line := 0
	for scanner.Scan() {
		line++
		var r Record
		if err := json.Unmarshal(scanner.Bytes(), &r); err != nil {
			return nil, fmt.Errorf("%s line %d: %w", path, line, err)
		}
		records = append(records, r)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return records, nil
}

func sessionFile(e os.DirEntry) (string, time.Time, bool) {
	name := e.Name()
	if e.IsDir() || !strings.HasSuffix(name, fileExt) {
		return "", time.Time{}, false
	}
	info, err := e.Info()
	if err != nil {
		return "", time.Time{}, false
	}
	return strings.TrimSuffix(name, fileExt), info.ModTime(), true
}

func (s Store) LatestSession() (string, error) {
	entries, err := os.ReadDir(s.dir)
	if errors.Is(err, os.ErrNotExist) {
		return "", ErrNoDetections
	}
	if err != nil {
		return "", fmt.Errorf("list detections: %w", err)
	}

	latest := ""
	var latestTime time.Time
	for _, e := range entries {
		session, modTime, ok := sessionFile(e)
		if ok && (latest == "" || modTime.After(latestTime)) {
			latest, latestTime = session, modTime
		}
	}
	if latest == "" {
		return "", ErrNoDetections
	}
	return latest, nil
}
