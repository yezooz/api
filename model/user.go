package model

import (
	"bitbucket.org/epicglue/api/connection/database/postgres"
	"database/sql"
	"fmt"
	"github.com/Sirupsen/logrus"
	"github.com/yezooz/null"
	"runtime/debug"
)

type User struct {
	Id        int64       `json:"id" gorm:"primary_key"`
	Username  string      `json:"username"`
	Password  null.String `json:"-"`
	Salt      null.String `json:"-"`
	Plan      *Plan       `json:"plan"`
	Devices   []*Device   `json:"-"`
	CreatedAt null.Time   `json:"-"`
	UpdatedAt null.Time   `json:"-"`
}

func (u User) TableName() string {
	return "user"
}

func loadBy(field string, value string) *User {
	query := fmt.Sprintf(`
		SELECT
			au.id,
			u.username,
			u.password,
			u.salt,
			au.email,
			u.created_at,
			u.updated_at
		FROM
			"user" AS u
		LEFT JOIN
			auth_user AS au ON (au.id = u.user_id)
		WHERE
			au.%s = $1
	`, field)

	u := User{}
	if err := u.mapRow(postgres.NewPostgres().DB().QueryRow(query, value)); err != nil {
		return nil
	}

	log.Debug("LoadUser")

	return &u
}

func LoadUser(id int64) *User {
	return loadBy("id", fmt.Sprintf("%d", id))
}

func LoadUserByUsername(username string) *User {
	return loadBy("username", username)
}

func (u *User) mapRow(row *sql.Row) error {
	err := row.Scan(
		&u.Id,
		&u.Username,
		&u.Password,
		&u.Salt,
		&u.CreatedAt,
		&u.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return err
	}

	if err != nil {
		log.WithFields(logrus.Fields{
			"stack": string(debug.Stack()),
		}).Error(err)

		return err
	}

	u.Plan = u.GetPlan()

	return nil
}

func (u *User) GetPlan() *Plan {
	if u.Plan == nil {
		u.Plan = ActivePlanByUser(u)
	}

	if u.Plan == nil {
		log.Panic("Plan not found")
	}

	return u.Plan
}

func (u *User) IndexName() string {
	return fmt.Sprintf("user_%d", u.Id)
}
