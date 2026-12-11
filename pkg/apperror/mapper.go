package apperror

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

func Map(err error) *AppError {
	if err == nil {
		return nil
	}

	// Already an application error.
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr
	}

	// GORM errors.
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return ErrNotFound

	case errors.Is(err, gorm.ErrDuplicatedKey):
		return ErrDuplicate

	case errors.Is(err, gorm.ErrForeignKeyViolated):
		return ErrForeignKeyConflict
	}

	// PostgreSQL errors.
	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) {
		switch pgErr.Code {

		case "23505":
			return Wrap(ErrDuplicate, err)

		case "23503":
			return Wrap(ErrForeignKeyConflict, err)

		case "23502":
			return Wrap(ErrValidation, err)

		case "23514":
			return Wrap(ErrBusinessRule, err)

		case "22P02":
			return Wrap(ErrInvalidParameter, err)

		case "22001":
			return Wrap(ErrValidation, err)

		case "40001", "40P01":
			return Wrap(ErrDatabase, err)

		case "08000", "08003", "08006":
			return Wrap(ErrServiceUnavailable, err)
		}
	}

	return Wrap(ErrInternal, err)
}
