package bootstrap

import (
	"github.com/efrainpb/go-eventcore/packages/logger"
	logcontract "github.com/efrainpb/go-eventcore/packages/logger/contracts"
)

func InitLogger() logcontract.Logger {

	return logger.New("template-go")
}
