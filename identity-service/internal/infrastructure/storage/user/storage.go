package user

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/meindokuse/cloud-drive/common/events/analytic"
	"github.com/meindokuse/cloud-drive/common/outbox"
	"github.com/meindokuse/cloud-drive/identity-service/internal/domain/entity"
	"github.com/meindokuse/cloud-drive/identity-service/internal/pkg/terror"
)

type Storage struct {
	pool *pgxpool.Pool
}

func NewStorage(pool *pgxpool.Pool) *Storage { return &Storage{pool: pool} }

const userColumns = "id, email, phone, password_hash, first_name, last_name, created_at"
const addressColumns = "id, user_id, city, address, is_default"

func (s *Storage) Create(ctx context.Context, user entity.User) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, "INSERT INTO users ("+userColumns+") VALUES ($1,$2,$3,$4,$5,$6,$7)",
			user.ID, user.Email, user.Phone, user.PasswordHash, user.FirstName, user.LastName, user.CreatedAt)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return terror.NewConflictErr("email or phone already registered", err)
		}
		if err != nil {
			return err
		}
		event := analytic.NewUserRegistered(user.ID, user.CreatedAt)
		return outbox.Enqueue(ctx, tx, user.ID, event.EventType, event)
	})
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
	rows, err := s.pool.Query(ctx, "SELECT "+addressColumns+" FROM user_addresses WHERE user_id = $1 ORDER BY is_default DESC, id", userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[entity.UserAddress])
}

func (s *Storage) CreateAddress(ctx context.Context, address entity.UserAddress) (*entity.UserAddress, error) {
	var result *entity.UserAddress
	err := s.withAddressTx(ctx, address.UserID, func(tx pgx.Tx) error {
		if address.IsDefault {
			if err := clearDefault(ctx, tx, address.UserID); err != nil {
				return err
			}
		}
		var err error
		result, err = scanAddress(tx.QueryRow(ctx, `INSERT INTO user_addresses (id, user_id, city, address, is_default)
   VALUES ($1, $2, $3, $4, $5 OR NOT EXISTS (SELECT 1 FROM user_addresses WHERE user_id = $2))
   RETURNING `+addressColumns, address.ID, address.UserID, address.City, address.Address, address.IsDefault))
		return err
	})
	return result, err
}

func (s *Storage) UpdateAddress(ctx context.Context, userID, id uuid.UUID, patch entity.AddressPatch) (*entity.UserAddress, error) {
	var result *entity.UserAddress
	err := s.withAddressTx(ctx, userID, func(tx pgx.Tx) error {
		if patch.MakeDefault {
			if err := clearDefault(ctx, tx, userID); err != nil {
				return err
			}
		}
		var err error
		result, err = scanAddress(tx.QueryRow(ctx, `UPDATE user_addresses
   SET city = COALESCE($3, city), address = COALESCE($4, address), is_default = $5 OR is_default
   WHERE user_id = $1 AND id = $2 RETURNING `+addressColumns, userID, id, patch.City, patch.Address, patch.MakeDefault))
		return err
	})
	return result, err
}

func (s *Storage) DeleteAddress(ctx context.Context, userID, id uuid.UUID) error {
	return s.withAddressTx(ctx, userID, func(tx pgx.Tx) error {
		var wasDefault bool
		err := tx.QueryRow(ctx, "DELETE FROM user_addresses WHERE user_id = $1 AND id = $2 RETURNING is_default", userID, id).Scan(&wasDefault)
		if err != nil {
			return mapNotFound(err, "address not found")
		}
		if !wasDefault {
			return nil
		}
		_, err = tx.Exec(ctx, `UPDATE user_addresses SET is_default = true
   WHERE id = (SELECT id FROM user_addresses WHERE user_id = $1 ORDER BY id LIMIT 1)`, userID)
		return err
	})
}

func (s *Storage) withAddressTx(ctx context.Context, userID uuid.UUID, apply func(pgx.Tx) error) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var id uuid.UUID
		if err := tx.QueryRow(ctx, "SELECT id FROM users WHERE id = $1 FOR UPDATE", userID).Scan(&id); err != nil {
			return mapNotFound(err, "user not found")
		}
		return apply(tx)
	})
}

func clearDefault(ctx context.Context, tx pgx.Tx, userID uuid.UUID) error {
	_, err := tx.Exec(ctx, "UPDATE user_addresses SET is_default = false WHERE user_id = $1 AND is_default", userID)
	return err
}

func scanAddress(row pgx.Row) (*entity.UserAddress, error) {
	var address entity.UserAddress
	err := row.Scan(&address.ID, &address.UserID, &address.City, &address.Address, &address.IsDefault)
	if err != nil {
		return nil, mapNotFound(err, "address not found")
	}
	return &address, nil
}

func mapNotFound(err error, message string) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return terror.NewNotFoundErr(message, err)
	}
	return err
}
