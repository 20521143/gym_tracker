package store_test

import (
	"database/sql"
	"os"
	"testing"

	"github.com/pakaremon/mfe/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	_ "github.com/lib/pq" // Ensure driver is registered
)

// Helper for pointers (Generics)
func ptr[T any](v T) *T {
	return &v
}

// setupTestDB handles connection and cleanup
func setupTestDB(t *testing.T) (*sql.DB, func()) {
	t.Helper()

	// Use env var or default for safety
	connStr := os.Getenv("TEST_DATABASE_URL")
	if connStr == "" {
		connStr = "host=localhost user=postgres password=password dbname=postgres port=5432 sslmode=disable"
	}

	db, err := sql.Open("postgres", connStr)
	require.NoError(t, err, "failed to open database")

	// Ensure connection is alive
	require.NoError(t, db.Ping(), "database is unreachable")

	// Run migrations
	err = store.Migrate(db, "../../migrations")
	require.NoError(t, err, "failed to run migrations")

	// Clean state
	_, err = db.Exec("TRUNCATE TABLE workout_entries, workouts RESTART IDENTITY CASCADE")
	require.NoError(t, err, "failed to truncate tables")

	cleanup := func() {
		db.Close()
	}

	return db, cleanup
}

func TestCreateWorkout(t *testing.T) {
	db, cleanup := setupTestDB(t)
	defer cleanup()

	s := store.NewPostgresWorkoutStore(db)

	tests := []struct {
		name    string
		workout *store.Workout
		wantErr bool
	}{
		{
			name: "Valid Workout Creation",
			workout: &store.Workout{
				Title:           "Push Day",
				Description:     "Chest and Triceps",
				DurationMinutes: 60,
				CaloriesBurned:  500,
				Entries: []store.WorkoutEntry{
					{ExerciseName: "Bench Press", Sets: 4, Reps: ptr(10), Weight: ptr(135.0), OrderIndex: 1},
					{ExerciseName: "Tricep Dips", Sets: 3, Reps: ptr(15), OrderIndex: 2},
				},
			},
			wantErr: false,
		},
		{
			name: "Missing Title - Should Fail",
			workout: &store.Workout{
				Description:     "Invalid workout",
				DurationMinutes: 45,
				Entries:         []store.WorkoutEntry{{ExerciseName: "Squats", Sets: 1}},
			},
			wantErr: true,
		},
		{
			name: "No Entries - Should Fail",
			workout: &store.Workout{
				Title:   "Rest Day",
				Entries: []store.WorkoutEntry{},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			created, err := s.CreateWorkout(tt.workout)

			if tt.wantErr {
				assert.Error(t, err)
				return // Don't run assertions on nil results
			}

			require.NoError(t, err)
			require.NotNil(t, created)

			// Validate Header
			assert.Equal(t, tt.workout.Title, created.Title)
			assert.NotEmpty(t, created.ID)

			// Validate Persistence
			retrieved, err := s.GetWorkoutByID(int64(created.ID))
			require.NoError(t, err)
			assert.Equal(t, created.ID, retrieved.ID)
			assert.Equal(t, len(tt.workout.Entries), len(retrieved.Entries))

			// Validate Entries
			for i, expectedEntry := range tt.workout.Entries {
				actualEntry := retrieved.Entries[i]
				assert.Equal(t, expectedEntry.ExerciseName, actualEntry.ExerciseName)
				assert.Equal(t, expectedEntry.Sets, actualEntry.Sets)
				assert.Equal(t, expectedEntry.Reps, actualEntry.Reps)
			}
		})
	}
}
