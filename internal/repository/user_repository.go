package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/itsAadi1/ainyx-solutions-intern-assignment/internal/models"
	"github.com/itsAadi1/ainyx-solutions-intern-assignment/internal/repository/db"
)

type UserRepository interface {
	CreateUser(name string, dob time.Time) (*models.User, error)
	GetUserByID(id int) (*models.User, error)
	ListUsers(limit, offset int) ([]models.User, error)
	UpdateUser(id int, name string, dob time.Time) (*models.User, error)
	DeleteUser(id int) error
	CountUsers() (int, error)
}

type userRepository struct {
	queries *db.Queries
	db      *sql.DB
}

func NewUserRepository(database *sql.DB) UserRepository {
	return &userRepository{
		queries: db.New(database),
		db:      database,
	}
}

func (r *userRepository) CreateUser(name string, dob time.Time) (*models.User, error) {
	ctx := context.Background()
	dbUser, err := r.queries.CreateUser(ctx, db.CreateUserParams{
		Name: name,
		Dob:  dob,
	})
	if err != nil {
		return nil, err
	}

	return &models.User{
		ID:        int(dbUser.ID),
		Name:      dbUser.Name,
		DOB:       dbUser.Dob,
		CreatedAt: dbUser.CreatedAt.Time,
		UpdatedAt: dbUser.UpdatedAt.Time,
	}, nil
}

func (r *userRepository) GetUserByID(id int) (*models.User, error) {
	ctx := context.Background()
	dbUser, err := r.queries.GetUserByID(ctx, int32(id))
	if err != nil {
		return nil, err
	}

	return &models.User{
		ID:        int(dbUser.ID),
		Name:      dbUser.Name,
		DOB:       dbUser.Dob,
		CreatedAt: dbUser.CreatedAt.Time,
		UpdatedAt: dbUser.UpdatedAt.Time,
	}, nil
}

func (r *userRepository) ListUsers(limit, offset int) ([]models.User, error) {
	ctx := context.Background()
	dbUsers, err := r.queries.ListUsers(ctx, db.ListUsersParams{
		Limit:  int32(limit),
		Offset: int32(offset),
	})
	if err != nil {
		return nil, err
	}

	users := make([]models.User, len(dbUsers))
	for i, dbUser := range dbUsers {
		users[i] = models.User{
			ID:        int(dbUser.ID),
			Name:      dbUser.Name,
			DOB:       dbUser.Dob,
			CreatedAt: dbUser.CreatedAt.Time,
			UpdatedAt: dbUser.UpdatedAt.Time,
		}
	}

	return users, nil
}

func (r *userRepository) UpdateUser(id int, name string, dob time.Time) (*models.User, error) {
	ctx := context.Background()
	dbUser, err := r.queries.UpdateUser(ctx, db.UpdateUserParams{
		ID:   int32(id),
		Name: name,
		Dob:  dob,
	})
	if err != nil {
		return nil, err
	}

	return &models.User{
		ID:        int(dbUser.ID),
		Name:      dbUser.Name,
		DOB:       dbUser.Dob,
		CreatedAt: dbUser.CreatedAt.Time,
		UpdatedAt: dbUser.UpdatedAt.Time,
	}, nil
}

func (r *userRepository) DeleteUser(id int) error {
	ctx := context.Background()
	return r.queries.DeleteUser(ctx, int32(id))
}

func (r *userRepository) CountUsers() (int, error) {
	ctx := context.Background()
	count, err := r.queries.CountUsers(ctx)
	if err != nil {
		return 0, err
	}
	return int(count), nil
}
