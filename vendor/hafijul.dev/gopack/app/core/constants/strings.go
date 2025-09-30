package constants

const (
	Success                     = "success"
	Failure                     = "failure"
	PostgresConnectionUrlFormat = "host=%s user=%s password=%s dbname=%s port=%s sslmode=disable"
	ServerAddressAndPortFormat  = "0.0.0.0:%v"
	InvalidAuthCredentials      = "invalid auth credentials"
	ParentChildKeyAccessFormat  = "%v.%v"
	TaskStatusProcessing        = "processing"
	TaskStatusCompleted         = "completed"
	TaskStatusFailed            = "failed"
	Id                          = "id"
)
