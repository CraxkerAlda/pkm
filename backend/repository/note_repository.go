package repository

import (
	"errors"
	"pkm/backend/database"
	"pkm/backend/domain"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type NoteRepository struct {
	db *gorm.DB
}

func NewNoteRepository() *NoteRepository {
	return &NoteRepository{db: database.DB}
}

func EnsureNotesTable() error {
	var count int
	if err := database.DB.Raw(`
		SELECT COUNT(*) FROM RDB$RELATIONS
		WHERE RDB$RELATION_NAME = 'OFFLINE_NOTES'
	`).Scan(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	return database.DB.Exec(`
		CREATE TABLE OFFLINE_NOTES (
			NOTE_ID CHAR(16) CHARACTER SET OCTETS NOT NULL PRIMARY KEY,
			PROFILE_ID CHAR(16) CHARACTER SET OCTETS NOT NULL,
			NOTE_TEXT VARCHAR(1000) NOT NULL,
			UPDATED_AT TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			CONSTRAINT FK_OFFLINE_NOTES_PROFILE FOREIGN KEY (PROFILE_ID) REFERENCES PROFILE(ID)
		)
	`).Error
}

func (r *NoteRepository) List(userID string) ([]domain.NoteDTO, error) {
	var notes []domain.NoteDTO
	err := r.db.Raw(`
		SELECT UUID_TO_CHAR(NOTE_ID) AS ID, NOTE_TEXT AS TEXT
		FROM OFFLINE_NOTES
		WHERE PROFILE_ID = ?
		ORDER BY UPDATED_AT DESC
	`, userBytes(userID)).Scan(&notes).Error
	return notes, err
}

func (r *NoteRepository) Create(note domain.NoteDTO, userID string) (string, bool, error) {
	noteID := note.ClientUUID
	if _, err := uuid.Parse(noteID); err != nil {
		noteID = uuid.New().String()
	}
	var existing int
	if err := r.db.Raw(`
		SELECT COUNT(*) FROM OFFLINE_NOTES
		WHERE NOTE_ID = CHAR_TO_UUID(?) AND PROFILE_ID = ?
	`, noteID, userBytes(userID)).Scan(&existing).Error; err != nil {
		return "", false, err
	}
	if existing > 0 {
		return noteID, false, nil
	}
	err := r.db.Exec(`
		INSERT INTO OFFLINE_NOTES (NOTE_ID, PROFILE_ID, NOTE_TEXT, UPDATED_AT)
		VALUES (CHAR_TO_UUID(?), ?, ?, CURRENT_TIMESTAMP)
	`, noteID, userBytes(userID), note.Text).Error
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return noteID, false, nil
	}
	if err != nil {
		var concurrent int
		r.db.Raw(`
			SELECT COUNT(*) FROM OFFLINE_NOTES
			WHERE NOTE_ID = CHAR_TO_UUID(?) AND PROFILE_ID = ?
		`, noteID, userBytes(userID)).Scan(&concurrent)
		if concurrent > 0 {
			return noteID, false, nil
		}
	}
	return noteID, true, err
}

func (r *NoteRepository) Update(noteID string, note domain.NoteDTO, userID string) error {
	result := r.db.Exec(`
		UPDATE OFFLINE_NOTES SET NOTE_TEXT = ?, UPDATED_AT = CURRENT_TIMESTAMP
		WHERE NOTE_ID = CHAR_TO_UUID(?) AND PROFILE_ID = ?
	`, note.Text, noteID, userBytes(userID))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *NoteRepository) Delete(noteID string, userID string) error {
	result := r.db.Exec(`
		DELETE FROM OFFLINE_NOTES
		WHERE NOTE_ID = CHAR_TO_UUID(?) AND PROFILE_ID = ?
	`, noteID, userBytes(userID))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
