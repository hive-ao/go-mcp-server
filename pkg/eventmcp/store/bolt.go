// @author Seok Kyun. Choi.
// @since 2026-07-09
package store

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"time"

	"go.etcd.io/bbolt"
)

var (
	eventsBucket  = []byte("events")
	cursorsBucket = []byte("cursors")
)

// BoltStore is a Store backed by a single bbolt file. Events are keyed by an
// auto-incrementing big-endian ID (via the bucket's built-in sequence), so
// List can range-scan in ID order without a secondary index.
type BoltStore struct {
	db *bbolt.DB
}

// Open creates or opens a bbolt-backed Store at path, creating the required
// buckets on first use.
func Open(path string) (*BoltStore, error) {
	db, err := bbolt.Open(path, 0o600, &bbolt.Options{Timeout: 5 * time.Second})
	if err != nil {
		return nil, fmt.Errorf("bbolt 파일을 열 수 없습니다 (%s): %w", path, err)
	}

	err = db.Update(func(tx *bbolt.Tx) error {
		if _, err := tx.CreateBucketIfNotExists(eventsBucket); err != nil {
			return err
		}
		_, err := tx.CreateBucketIfNotExists(cursorsBucket)
		return err
	})
	if err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("bbolt 버킷을 생성할 수 없습니다: %w", err)
	}

	return &BoltStore{db: db}, nil
}

func idKey(id uint64) []byte {
	b := make([]byte, 8)
	binary.BigEndian.PutUint64(b, id)
	return b
}

func cursorKey(source, key string) []byte {
	return []byte(source + "\x00" + key)
}

// Append implements Store.
func (s *BoltStore) Append(_ context.Context, e Event) (Event, error) {
	err := s.db.Update(func(tx *bbolt.Tx) error {
		b := tx.Bucket(eventsBucket)
		id, err := b.NextSequence()
		if err != nil {
			return err
		}
		e.ID = int64(id)
		if e.ReceivedAt.IsZero() {
			e.ReceivedAt = time.Now().UTC()
		}

		data, err := json.Marshal(e)
		if err != nil {
			return fmt.Errorf("이벤트를 직렬화할 수 없습니다: %w", err)
		}
		return b.Put(idKey(id), data)
	})
	if err != nil {
		return Event{}, err
	}
	return e, nil
}

// List implements Store.
func (s *BoltStore) List(_ context.Context, since int64, limit int) ([]Event, error) {
	if limit <= 0 {
		limit = 50
	}
	if since < 0 {
		since = 0
	}

	var events []Event
	err := s.db.View(func(tx *bbolt.Tx) error {
		c := tx.Bucket(eventsBucket).Cursor()
		start := idKey(uint64(since) + 1)
		for k, v := c.Seek(start); k != nil && len(events) < limit; k, v = c.Next() {
			var e Event
			if err := json.Unmarshal(v, &e); err != nil {
				return fmt.Errorf("이벤트를 역직렬화할 수 없습니다: %w", err)
			}
			events = append(events, e)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return events, nil
}

// GetCursor implements Store.
func (s *BoltStore) GetCursor(_ context.Context, source, key string) (Cursor, bool, error) {
	var cursor Cursor
	found := false
	err := s.db.View(func(tx *bbolt.Tx) error {
		v := tx.Bucket(cursorsBucket).Get(cursorKey(source, key))
		if v == nil {
			return nil
		}
		found = true
		cursor = Cursor{Source: source, Key: key, Value: string(v)}
		return nil
	})
	if err != nil {
		return Cursor{}, false, err
	}
	return cursor, found, nil
}

// SetCursor implements Store.
func (s *BoltStore) SetCursor(_ context.Context, c Cursor) error {
	return s.db.Update(func(tx *bbolt.Tx) error {
		return tx.Bucket(cursorsBucket).Put(cursorKey(c.Source, c.Key), []byte(c.Value))
	})
}

// Close implements Store.
func (s *BoltStore) Close() error {
	return s.db.Close()
}
