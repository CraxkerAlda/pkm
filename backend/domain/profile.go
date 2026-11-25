package domain

type Profile struct {
	ID        string `gorm:"column:ID;primaryKey" json:"id"`
	Firstname string `gorm:"column:FIRSTNAME" json:"firstname"`
	Lastname  string `gorm:"column:LASTNAME" json:"lastname"`
	Username  string `gorm:"column:USERNAME" json:"username"`
	Password  string `gorm:"column:PASSWORD" json:"password"`
	Email     string `gorm:"column:EMAIL" json:"email"`
}
