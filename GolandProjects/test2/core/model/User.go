package model

type User struct {
	ID     uint   `json:"id" gorm:"primaryKey;autoIncrement"`
	Nom    string `json:"nom"`
	Prenom string `json:"prenom"`
}
