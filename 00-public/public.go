package public

import (
	"encoding/json"
	"fmt"
)

func Printer(data any) {
	printdata, _ := json.MarshalIndent(data, "", "  ")
	fmt.Println(string(printdata))
}
