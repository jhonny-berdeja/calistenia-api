package student

import (
	"context"
	"fmt"

	"github.com/jhonny-berdeja/calistenia-api/internal/common/database/repository/calistenia/users_routines"
)

type userRoutineRepository interface {
	ListRoutinesWithExercises(ctx context.Context, userID int64) ([]users_routines.RoutineExerciseRow, error)
}

type Service struct {
	userRoutineRepo userRoutineRepository
}

func NewService(userRoutineRepo userRoutineRepository) *Service {
	return &Service{userRoutineRepo: userRoutineRepo}
}

func (s *Service) GetRoutines(ctx context.Context, userID int64) ([]RoutineResponse, error) {
	rows, listErr := s.userRoutineRepo.ListRoutinesWithExercises(ctx, userID)
	if listErr != nil {
		return nil, fmt.Errorf("get routines: %w", listErr)
	}

	result := make([]RoutineResponse, 0)
	indexByID := make(map[int64]int)
	for _, row := range rows {
		position, seen := indexByID[row.RoutineID]
		if !seen {
			result = append(result, RoutineResponse{
				ID:        row.RoutineID,
				Name:      row.RoutineName,
				Exercises: make([]ExerciseResponse, 0),
			})
			position = len(result) - 1
			indexByID[row.RoutineID] = position
		}
		if row.ExerciseID != nil && row.ExerciseName != nil {
			result[position].Exercises = append(result[position].Exercises, ExerciseResponse{
				ID:   *row.ExerciseID,
				Name: *row.ExerciseName,
			})
		}
	}

	return result, nil
}
