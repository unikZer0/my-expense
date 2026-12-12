package models

type ReportFilter struct {
	Convert    bool
	Search     string
	Period     string
	StartDate  string
	EndDate    string
	Timezone   string
	Currency   string
	CategoryID *string
}
type ReportRow struct {
	StartDate string `json:"start_date"`
	EndDate   string `json:"end_date"`
	Total     string `json:"total"`
	Count     int64  `json:"count"`
	Average   string `json:"average"`
	Partial   bool   `json:"partial"`
}
type ReportCategory struct {
	CategoryID string `json:"category_id"`
	Name       string `json:"name"`
	Available  bool   `json:"available"`
	Total      string `json:"total"`
	Count      int64  `json:"count"`
	Percentage string `json:"percentage"`
}
type Report struct {
	Conversion *ReportConversion `json:"conversion,omitempty"`
	Period     string            `json:"period"`
	StartDate  string            `json:"start_date"`
	EndDate    string            `json:"end_date"`
	Timezone   string            `json:"timezone"`
	Currency   string            `json:"currency"`
	CategoryID *string           `json:"category_id"`
	Total      string            `json:"total"`
	Count      int64             `json:"count"`
	Average    string            `json:"average"`
	Rows       []ReportRow       `json:"rows"`
	Categories []ReportCategory  `json:"categories"`
}
