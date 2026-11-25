package repository

import (
	"pkm/backend/database"

	"gorm.io/gorm"
)

// userAccount es un struct temporal interno para el manejo del login
type userAccount struct {
	ID        string `gorm:"column:ID" json:"id"`
	Firstname string `gorm:"column:FIRSTNAME" json:"firstname"`
	Lastname  string `gorm:"column:LASTNAME" json:"lastname"`
	ImageSrc  string `json:"imageSrc"`
	Password  string `gorm:"column:PASSWORD" json:"-"`
}

type AuthRepository struct {
	db *gorm.DB
}

func NewAuthRepository() *AuthRepository {
	return &AuthRepository{db: database.DB}
}

func (r *AuthRepository) UserAccount(username string) *userAccount {
	var userAcc userAccount

	// Consulta directa a Firebird sin conversiones MySQL raras
	r.db.Raw(`
		SELECT ID, FIRSTNAME, LASTNAME, PASSWORD
		FROM PROFILE
		WHERE USERNAME = ?`, username).Scan(&userAcc)

	// Usamos un sprite de entrenador por defecto como imagen de perfil
	userAcc.ImageSrc = "https://raw.githubusercontent.com/PokeAPI/sprites/master/sprites/items/poke-ball.png"
	return &userAcc
}

func (r *AuthRepository) UpdatePasswd(userName string, hashPasswd string) error {
	qry := `
		UPDATE PROFILE SET
			PASSWORD = ?
		WHERE USERNAME = ?  
	`
	return r.db.Exec(qry, hashPasswd, userName).Error
}
