package event

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/assert"
)

func TestGetEvents(t *testing.T) {
	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()

	repo := NewRepository(db)

	rows := sqlmock.NewRows([]string{"id", "name", "description", "venue_id", "performer_id", "date", "category"}).
		AddRow(1, "Event 1", "Desc 1", 1, 1, time.Now(), "Music").
		AddRow(2, "Event 2", "Desc 2", 1, 2, time.Now(), "Sports")

	mock.ExpectQuery("SELECT id, name, description, venue_id, performer_id, date, category FROM events").
		WillReturnRows(rows)

	events, err := repo.GetEvents(context.Background(), "", "")
	
	assert.NoError(t, err)
	assert.Len(t, events, 2)
	assert.Equal(t, "Event 1", events[0].Name)

	// Test Category Filter
	rows2 := sqlmock.NewRows([]string{"id", "name", "description", "venue_id", "performer_id", "date", "category"}).
		AddRow(1, "Event 1", "Desc 1", 1, 1, time.Now(), "Music")
	
	mock.ExpectQuery("SELECT id, name, description, venue_id, performer_id, date, category FROM events WHERE 1=1 AND category = \\$1").
		WithArgs("Music").
		WillReturnRows(rows2)

	events, err = repo.GetEvents(context.Background(), "Music", "")
	assert.NoError(t, err)
	assert.Len(t, events, 1)
}
