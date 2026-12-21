package teacher

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jhonny-berdeja/calistenia-api/internal/common/database/repository/auth/users"
	"github.com/jhonny-berdeja/calistenia-api/internal/common/database/repository/calistenia/exercises"
	"github.com/jhonny-berdeja/calistenia-api/internal/common/database/repository/calistenia/routines"
	"github.com/jhonny-berdeja/calistenia-api/internal/common/database/repository/calistenia/routines_exercises"
	"github.com/jhonny-berdeja/calistenia-api/internal/common/database/repository/calistenia/users_routines"
	"github.com/jhonny-berdeja/calistenia-api/internal/modules/auth"
)

var (
	ErrExerciseNameTaken      = errors.New("an exercise with that name already exists")
	ErrRoutineNameTaken       = errors.New("a routine with that name already exists")
	ErrExerciseNotFound       = errors.New("exercise not found")
	ErrRoutineNotFound        = errors.New("routine not found")
	ErrStudentNotFound        = errors.New("student not found")
	ErrRoutineAlreadyAssigned = errors.New("routine is already assigned to the student")
)

// The interfaces are declared on the consumer side so the service depends
// on abstractions and not on the concrete repositories.

type exerciseRepository interface {
	GetByID(ctx context.Context, id int64) (*exercises.Exercise, error)
	ExistsByName(ctx context.Context, name string) (bool, error)
	Create(ctx context.Context, name string) (*exercises.Exercise, error)
}

type routineRepository interface {
	GetByID(ctx context.Context, id int64) (*routines.Routine, error)
	ExistsByName(ctx context.Context, name string) (bool, error)
	Create(ctx context.Context, name string) (*routines.Routine, error)
}

type routineExerciseRepository interface {
	GetByIDs(ctx context.Context, routineID, exerciseID int64) (*routines_exercises.RoutineExercise, error)
	Create(ctx context.Context, routineID, exerciseID int64) (*routines_exercises.RoutineExercise, error)
}

type userRoutineRepository interface {
	GetByIDs(ctx context.Context, userID, routineID int64) (*users_routines.UserRoutine, error)
	Create(ctx context.Context, userID, routineID int64) (*users_routines.UserRoutine, error)
}

type userRepository interface {
	GetByID(ctx context.Context, id int64) (*users.User, error)
}

type roleRepository interface {
	GetNamesByUserID(ctx context.Context, userID int64) ([]string, error)
}

type Service struct {
	exerciseRepo        exerciseRepository
	routineRepo         routineRepository
	routineExerciseRepo routineExerciseRepository
	userRoutineRepo     userRoutineRepository
	userRepo            userRepository
	roleRepo            roleRepository
}

func NewService(
	exerciseRepo exerciseRepository,
	routineRepo routineRepository,
	routineExerciseRepo routineExerciseRepository,
	userRoutineRepo userRoutineRepository,
	userRepo userRepository,
	roleRepo roleRepository,
) *Service {
	return &Service{
		exerciseRepo:        exerciseRepo,
		routineRepo:         routineRepo,
		routineExerciseRepo: routineExerciseRepo,
		userRoutineRepo:     userRoutineRepo,
		userRepo:            userRepo,
		roleRepo:            roleRepo,
	}
}

func (s *Service) CreateStudent() string {
	return "create student: not implemented yet"
}

// CreateRoutine stores a new routine and returns it.
// It returns ErrRoutineNameTaken when a routine with the same name already exists.
func (s *Service) CreateRoutine(ctx context.Context, req CreateRoutineRequest) (RoutineResponse, error) {
	name := strings.TrimSpace(req.Name)

	exists, existsErr := s.routineRepo.ExistsByName(ctx, name)
	if existsErr != nil {
		return RoutineResponse{}, fmt.Errorf("create routine: %w", existsErr)
	}
	if exists {
		return RoutineResponse{}, ErrRoutineNameTaken
	}

	created, createErr := s.routineRepo.Create(ctx, name)
	if createErr != nil {
		return RoutineResponse{}, fmt.Errorf("create routine: %w", createErr)
	}

	return RoutineResponse{ID: created.ID, Name: created.Name}, nil
}

// CreateExercise stores a new exercise and returns it.
// It returns ErrExerciseNameTaken when an exercise with the same name already exists.
func (s *Service) CreateExercise(ctx context.Context, req CreateExerciseRequest) (ExerciseResponse, error) {
	name := strings.TrimSpace(req.Name)

	exists, existsErr := s.exerciseRepo.ExistsByName(ctx, name)
	if existsErr != nil {
		return ExerciseResponse{}, fmt.Errorf("create exercise: %w", existsErr)
	}
	if exists {
		return ExerciseResponse{}, ErrExerciseNameTaken
	}

	created, createErr := s.exerciseRepo.Create(ctx, name)
	if createErr != nil {
		return ExerciseResponse{}, fmt.Errorf("create exercise: %w", createErr)
	}

	return ExerciseResponse{ID: created.ID, Name: created.Name}, nil
}

// AssignExerciseToRoutine adds an existing exercise to an existing routine.
// Both must exist, otherwise it returns ErrRoutineNotFound or ErrExerciseNotFound.
// The boolean is true when the link was created now and false when it already existed.
func (s *Service) AssignExerciseToRoutine(ctx context.Context, routineID int64, req AssignExerciseRequest) (RoutineExerciseResponse, bool, error) {
	_, routineErr := s.routineRepo.GetByID(ctx, routineID)
	if errors.Is(routineErr, routines.ErrNotFound) {
		return RoutineExerciseResponse{}, false, ErrRoutineNotFound
	}
	if routineErr != nil {
		return RoutineExerciseResponse{}, false, fmt.Errorf("assign exercise to routine: %w", routineErr)
	}

	_, exerciseErr := s.exerciseRepo.GetByID(ctx, req.ExerciseID)
	if errors.Is(exerciseErr, exercises.ErrNotFound) {
		return RoutineExerciseResponse{}, false, ErrExerciseNotFound
	}
	if exerciseErr != nil {
		return RoutineExerciseResponse{}, false, fmt.Errorf("assign exercise to routine: %w", exerciseErr)
	}

	existing, existingErr := s.routineExerciseRepo.GetByIDs(ctx, routineID, req.ExerciseID)
	if existingErr == nil {
		return ToRoutineExerciseResponse(*existing), false, nil
	}
	if !errors.Is(existingErr, routines_exercises.ErrNotFound) {
		return RoutineExerciseResponse{}, false, fmt.Errorf("assign exercise to routine: %w", existingErr)
	}

	created, createErr := s.routineExerciseRepo.Create(ctx, routineID, req.ExerciseID)
	if errors.Is(createErr, routines_exercises.ErrAlreadyExists) {
		// Another request created the same link between the check and the insert.
		raced := routines_exercises.RoutineExercise{RoutineID: routineID, ExerciseID: req.ExerciseID}
		return ToRoutineExerciseResponse(raced), false, nil
	}
	if createErr != nil {
		return RoutineExerciseResponse{}, false, fmt.Errorf("assign exercise to routine: %w", createErr)
	}

	return ToRoutineExerciseResponse(*created), true, nil
}

// AssignRoutineToStudent gives an existing routine to an existing student.
// The target user must have the STUDENT role, otherwise it returns ErrStudentNotFound.
// It returns ErrRoutineNotFound when the routine does not exist.
// The boolean is true when the link was created now and false when it already existed.
func (s *Service) AssignRoutineToStudent(ctx context.Context, studentID int64, req AssignRoutineRequest) (StudentRoutineResponse, bool, error) {
	_, userErr := s.userRepo.GetByID(ctx, studentID)
	if errors.Is(userErr, users.ErrNotFound) {
		return StudentRoutineResponse{}, false, ErrStudentNotFound
	}
	if userErr != nil {
		return StudentRoutineResponse{}, false, fmt.Errorf("assign routine to student: %w", userErr)
	}

	roleNames, rolesErr := s.roleRepo.GetNamesByUserID(ctx, studentID)
	if rolesErr != nil {
		return StudentRoutineResponse{}, false, fmt.Errorf("assign routine to student: %w", rolesErr)
	}
	if !slices.Contains(roleNames, auth.RoleStudent) {
		return StudentRoutineResponse{}, false, ErrStudentNotFound
	}

	_, routineErr := s.routineRepo.GetByID(ctx, req.RoutineID)
	if errors.Is(routineErr, routines.ErrNotFound) {
		return StudentRoutineResponse{}, false, ErrRoutineNotFound
	}
	if routineErr != nil {
		return StudentRoutineResponse{}, false, fmt.Errorf("assign routine to student: %w", routineErr)
	}

	existing, existingErr := s.userRoutineRepo.GetByIDs(ctx, studentID, req.RoutineID)
	if existingErr == nil {
		return ToStudentRoutineResponse(*existing), false, nil
	}
	if !errors.Is(existingErr, users_routines.ErrNotFound) {
		return StudentRoutineResponse{}, false, fmt.Errorf("assign routine to student: %w", existingErr)
	}

	created, createErr := s.userRoutineRepo.Create(ctx, studentID, req.RoutineID)
	if errors.Is(createErr, users_routines.ErrAlreadyExists) {
		// Another request created the same link between the check and the insert.
		raced := users_routines.UserRoutine{UserID: studentID, RoutineID: req.RoutineID}
		return ToStudentRoutineResponse(raced), false, nil
	}
	if createErr != nil {
		return StudentRoutineResponse{}, false, fmt.Errorf("assign routine to student: %w", createErr)
	}

	return ToStudentRoutineResponse(*created), true, nil
}
