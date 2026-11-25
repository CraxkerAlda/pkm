package repository

import (
	"pkm/backend/database"
	"pkm/backend/domain"

	"gorm.io/gorm"
)

type ProfileRepository struct {
	db *gorm.DB
}

func NewProfileRepository() *ProfileRepository {
	return &ProfileRepository{db: database.DB}
}

func (r *ProfileRepository) GetAll() []domain.Profile {
	var profiles []domain.Profile

	r.db.Raw(`
		SELECT ID, FIRSTNAME, LASTNAME, USERNAME, EMAIL
		FROM PROFILE
	`).Scan(&profiles)

	return profiles
}

func (r *ProfileRepository) GetByID(id string) *domain.Profile {
	var profile domain.Profile

	r.db.Raw(`
		SELECT ID, FIRSTNAME, LASTNAME, USERNAME, EMAIL
		FROM PROFILE
		WHERE ID = ?`, id).Scan(&profile)

	return &profile
}

func (r *ProfileRepository) Create(p *domain.Profile) error {
	// Usamos la función nativa GEN_UUID() de Firebird directamente en el INSERT
	qry := `
		INSERT INTO PROFILE (ID, FIRSTNAME, LASTNAME, USERNAME, PASSWORD, EMAIL)
		VALUES (GEN_UUID(), ?, ?, ?, ?, ?)
	`
	return r.db.Exec(qry, p.Firstname, p.Lastname, p.Username, p.Password, p.Email).Error
}

func (r *ProfileRepository) Update(p *domain.Profile) error {
	qry := `
		UPDATE PROFILE SET
			FIRSTNAME = ?,
			LASTNAME = ?,
			EMAIL = ?,
			USERNAME = ?
		WHERE ID = ?
	`
	return r.db.Exec(qry, p.Firstname, p.Lastname, p.Email, p.Username, p.ID).Error
}

func (r *ProfileRepository) Delete(id string) error {
	qry := `DELETE FROM PROFILE WHERE ID = ?`
	return r.db.Exec(qry, id).Error
}


// Verificar si el Username ya existe en Firebird
func (r *ProfileRepository) ExistsUsername(username string) bool {
	var count int64
	r.db.Raw("SELECT COUNT(*) FROM PROFILE WHERE USERNAME = ?", username).Scan(&count)
	return count > 0
}

// Verificar si el Email ya existe en Firebird
func (r *ProfileRepository) ExistsEmail(email string) bool {
	var count int64
	r.db.Raw("SELECT COUNT(*) FROM PROFILE WHERE EMAIL = ?", email).Scan(&count)
	return count > 0
}