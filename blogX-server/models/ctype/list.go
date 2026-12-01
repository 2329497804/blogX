package ctype

import (
	"database/sql/driver"
	"fmt"
	"strings"
)

type List []string

func (l List) Value() (driver.Value, error) {
	if l == nil || len(l) == 0 {
		return nil, nil
	}
	value := strings.Join(l, ",")
	return value, nil
}

func (l *List) Scan(value any) error {
	//fmt.Printf("%v | %T\n", value, value)
	v, ok := value.([]uint8)
	if !ok {
		return fmt.Errorf("value.(uint8) is fail")
	}
	list := strings.Split(string(v), ",")
	*l = list
	return nil
}
