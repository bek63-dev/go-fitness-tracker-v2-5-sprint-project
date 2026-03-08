package actioninfo

import (
	"fmt"
	"log"
)

type DataParser interface {
	Parse(datastring string) (err error)
	ActionInfo() (string, error)
}

func Info(dataset []string, dp DataParser) {
	for _, v := range dataset {
		err := dp.Parse(v)
		if err != nil {
			log.Println(err)
			continue
		}
		actionInfo, err := dp.ActionInfo()
		if err != nil {
			log.Println(err)
			continue // проверить в тестах, нужно ли?
		}
		fmt.Println(actionInfo)
	}
}
