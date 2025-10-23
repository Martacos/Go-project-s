package command

type UserCreatedCommand struct {
	Nom    string `json:"nom"`
	Prenom string `json:"prenom"`
}
