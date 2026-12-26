package model

type ReportType string
type ReportStatus string
type LastUpdatedBy string

const (
	Infrastructure ReportType = "INFRASTRUCTURE"
	Environment    ReportType = "ENVIRONMENT"
	Safety         ReportType = "SAFETY"
	Traffic        ReportType = "TRAFFIC"
	PublicFacility ReportType = "PUBLIC_FACILITY"
	Waste          ReportType = "WASTE"
	Water          ReportType = "WATER"
	Electricity    ReportType = "ELECTRICITY"
	Health         ReportType = "HEALTH"
	Social         ReportType = "SOCIAL"
	Education      ReportType = "EDUCATION"
	Administrative ReportType = "ADMINISTRATIVE"
	Disaster       ReportType = "DISASTER"
	Other          ReportType = "OTHER"

	RESOLVED             ReportStatus = "RESOLVED"
	WAITING_CONFIRMATION ReportStatus = "WAITING_CONFIRMATION"
	ON_PROGRESS          ReportStatus = "ON_PROGRESS"
	WAITING              ReportStatus = "WAITING"
	EXPIRED              ReportStatus = "EXPIRED"
	POTENTIALLY_RESOLVED ReportStatus = "POTENTIALLY_RESOLVED"

	System LastUpdatedBy = "SYSTEM"
	Owner  LastUpdatedBy = "OWNER"
)
