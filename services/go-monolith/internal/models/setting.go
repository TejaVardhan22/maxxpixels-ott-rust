package models

type Setting struct {
	Key   string `json:"key" db:"key"`
	Value string `json:"value" db:"value"`
}

func (Setting) TableName() string { return "settings" }
