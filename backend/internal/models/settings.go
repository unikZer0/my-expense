package models

type UserSettings struct {
	Currency   string `json:"currency"`
	Timezone   string `json:"timezone"`
	Language   string `json:"language"`
	DateFormat string `json:"date_format"`
}

type SettingsPatch struct {
	Currency   *string `json:"currency"`
	Timezone   *string `json:"timezone"`
	Language   *string `json:"language"`
	DateFormat *string `json:"date_format"`
}
