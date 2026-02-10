package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(string) error
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, v := range dataset {
		err := dp.Parse(v)
		if err != nil {
			log.Println("incorrect data for parsing in Info(). Error: ", err)
			continue
		}

		message, err := dp.ActionInfo()
		if err != nil {
			log.Println("incorrect data returned from ActionInfo() in Info(). Error: ", err)
		}
		fmt.Println(message)
	}
}
