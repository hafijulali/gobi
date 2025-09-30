package constants

const (
	LogDirName           = "logs"
	LogFileName          = "app.log"
	LogFilePath          = LogDirName + "/" + LogFileName // INFO : Hardcoding to prevent extra logic for this
	LogMaxSize           = 10
	LogMaxBackups        = 5
	LogMaxAge            = 30
	CompressLog          = true
	LoggerSkipFrameCount = 3
)
