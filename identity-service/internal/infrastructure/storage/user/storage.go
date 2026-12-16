package user

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/domain/entity"
	"github.com/Egor-Pomidor-pdf/db_project/identity-service/internal/pkg/terror"
)

type Storage struct {
	pool *pgxpool.Pool
}

func NewStorage(pool *pgxpool.Pool) *Storage { return &Storage{pool: pool} }

const userColumns = "id, email, phone, password_hash, first_name, last_name, created_at"
const addressColumns = "id, user_id, pickup_point_id"

func (s *Storage) Create(ctx context.Context, user entity.User) error {
	_, err := s.pool.Exec(ctx, "INSERT INTO users ("+userColumns+") VALUES ($1,$2,$3,$4,$5,$6,$7)",
		user.ID, user.Email, user.Phone, user.PasswordHash, user.FirstName, user.LastName, user.CreatedAt)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return terror.NewConflictErr("email or phone already registered", err)
	}
	return err
}

func (s *Storage) FindByEmail(ctx context.Context, email string) (*entity.User, error) {
	return scanUser(s.pool.QueryRow(ctx, "SELECT "+userColumns+" FROM users WHERE email = $1", email))
}

func (s *Storage) FindByID(ctx context.Context, id uuid.UUID) (*entity.User, error) {
	return scanUser(s.pool.QueryRow(ctx, "SELECT "+userColumns+" FROM users WHERE id = $1", id))
}

func (s *Storage) UpdateProfile(ctx context.Context, id uuid.UUID, patch entity.ProfilePatch) (*entity.User, error) {
	return scanUser(s.pool.QueryRow(ctx, `UPDATE users SET first_name = COALESCE($2, first_name),
  last_name = COALESCE($3, last_name) WHERE id = $1 RETURNING `+userColumns, id, patch.FirstName, patch.LastName))
}

func scanUser(row pgx.Row) (*entity.User, error) {
	var user entity.User
	err := row.Scan(&user.ID, &user.Email, &user.Phone, &user.PasswordHash, &user.FirstName, &user.LastName, &user.CreatedAt)
	if err != nil {
		return nil, mapNotFound(err, "user not found")
	}
	return &user, nil
}

func (s *Storage) ListAddresses(ctx context.Context, userID uuid.UUID) ([]entity.UserAddress, error) {
	rows, err := s.pool.Query(ctx, "SELECT "+addressColumns+" FROM user_addresses WHERE user_id = $1 ORDER BY id", userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[entity.UserAddress])
}

func (s *Storage) CreateAddress(ctx context.Context, address entity.UserAddress) (*entity.UserAddress, error) {
	var result entity.UserAddress
	err := s.pool.QueryRow(ctx, `INSERT INTO user_addresses (id,user_id,pickup_point_id) VALUES ($1,$2,$3)
 ON CONFLICT (user_id,pickup_point_id) DO UPDATE SET pickup_point_id=EXCLUDED.pickup_point_id
 RETURNING id,user_id,pickup_point_id`, address.ID, address.UserID, address.PickupPointID).Scan(&result.ID, &result.UserID, &result.PickupPointID)
	return &result, err
}

func (s *Storage) DeleteAddress(ctx context.Context, userID, id uuid.UUID) error {
	tag, err := s.pool.Exec(ctx, "DELETE FROM user_addresses WHERE user_id=$1 AND id=$2", userID, id)
	if err == nil && tag.RowsAffected() == 0 {
		return terror.NewNotFoundErr("address not found", pgx.ErrNoRows)
	}
	return err
}

func mapNotFound(err error, message string) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return terror.NewNotFoundErr(message, err)
	}
	return err
}

func (s *Storage) HasPoint(ctx context.Context, userID, pointID uuid.UUID) (bool, error) {
	var saved bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM user_addresses WHERE user_id=$1 AND pickup_point_id=$2)`, userID, pointID).Scan(&saved)
	return saved, err
}
