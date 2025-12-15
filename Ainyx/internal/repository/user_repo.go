package repository

import (
	"context"
	"time"

	"ainyx/db"
	"ainyx/internal/models"

	

	"errors"
)


type UserRepo struct{}

func (r *UserRepo) Create(ctx context.Context, user models.User) (models.User, error) {
	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return user, err
	}
	defer tx.Rollback(ctx)

	err = tx.QueryRow(ctx,
		`INSERT INTO users (name, dob)
		 VALUES ($1, $2)
		 RETURNING id`,
		user.Name,
		user.DOB.Format("2006-01-02"), // 🔥 FIX HERE
	).Scan(&user.ID)

	if err != nil {
		return user, err
	}

	return user, tx.Commit(ctx)
}


func (r *UserRepo) GetByID(ctx context.Context, id int) (models.User, error) {
	var u models.User
	var dob time.Time

	err := db.Pool.QueryRow(ctx,
		`SELECT id, name, dob FROM users WHERE id=$1`,
		id,
	).Scan(&u.ID, &u.Name, &dob)

	if err != nil {
		return u, err
	}

	u.DOB = models.Date{Time: dob}
	return u, nil
}

func (r *UserRepo) List(ctx context.Context) ([]models.User, error) {
	rows, err := db.Pool.Query(ctx, `SELECT id, name, dob FROM users`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []models.User

	for rows.Next() {
		var u models.User
		var dob time.Time

		if err := rows.Scan(&u.ID, &u.Name, &dob); err != nil {
			return nil, err
		}

		u.DOB = models.Date{Time: dob}
		users = append(users, u)
	}
	return users, nil
}

func (r *UserRepo) Delete(ctx context.Context, id int) error {
	
	cmdTag, err := db.Pool.Exec(ctx,
		`DELETE FROM users WHERE id=$1`,
		id,
	)
	if err != nil {
		return err
	}

	if cmdTag.RowsAffected() == 0 {
		return errors.New("not found")
	}
	return nil
}