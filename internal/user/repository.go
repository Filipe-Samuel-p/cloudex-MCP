package user

import "github.com/jmoiron/sqlx"

type UserRepository struct {
	DB *sqlx.DB
}

func (r UserRepository) CreateNewUser(newUser User) (User, error) {

	query := `INSERT INTO tb_user (name, email, password_hash, role) 
	          VALUES ($1, $2, $3, $4)
	          RETURNING *` //Precisa para retornar o valor

	var createdUser User

	err := r.DB.Get(
		&createdUser,
		query,
		newUser.Name,
		newUser.Email,
		newUser.Password,
		newUser.Role,
	)

	if err != nil {
		return User{}, err
	}

	return createdUser, nil
}
