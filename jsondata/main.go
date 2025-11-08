package main

import (
	"encoding/json"
	"fmt"
	"time"
)

type myJSON struct {
	IntValue        int       `json:"intValue"`
	BoolValue       bool      `json:"boolValue"`
	StringValue     string    `json:"stringValue"`
	DateValue       time.Time `json:"dateValue"`
	ObjectValue     *myObject `json:"objectValue"`
	NullStringValue *string   `json:"nullStringValue, omitempty"`
	NullIntValue    *int      `json:"nullIntValue"`
	EmptyString     string    `json:"emptyString, omitempty"`
}

type myObject struct {
	ArrayValue []int `json:"arrayValue"`
}

func main() {
	//otherIntValue := 4321
	/*data := &myJSON{
		IntValue:        23,
		BoolValue:       true,
		StringValue:     "hello!",
		DateValue:       time.Date(2025, 11, 1, 1, 3, 0, 0, time.UTC),
		ObjectValue:     &myObject{ArrayValue: []int{1, 2, 3, 4}},
		NullStringValue: nil,
		NullIntValue:    &otherIntValue,
	}*/

	jsonStrData := `{
	"intValue":1234,
			"boolValue":true,
			"stringValue":"hello!",
			"dateValue":"2022-03-02T09:10:00Z",
			"objectValue":{
				"arrayValue":[1,2,3,4]
			},
			"nullStringValue":null,
			"nullIntValue":null,
			"extraValue": 123
	}`

	var data *myJSON
	err := json.Unmarshal([]byte(jsonStrData), &data)
	if err != nil {
		fmt.Printf("cannot unmarshal json:%s\n", err)
		return
	}
	//fmt.Printf("json map\n %v\n", data)

	fmt.Printf("json struct %#v\n", data)
	fmt.Printf("dateValue: %#v\n", data.DateValue)
	fmt.Printf("objectValue: %#v\n", data.ObjectValue)

	/*rawDateValue, ok := data["dateValue"]
	if !ok {
		fmt.Printf("dateValue does not exist\n")
		return
	}
	fmt.Printf("rawDateValue: %s\n", rawDateValue)
	dateValue, ok := rawDateValue.(string)
	if !ok {
		fmt.Printf("dateValue is not a string\n")
		return
	}
	fmt.Printf("date value: %s\n", dateValue)
	*/

	//jsonData, err := json.Marshal(data)
	//if err != nil {
	//	fmt.Printf("cannot conver to json:%s\n", err)
	//}
	//fmt.Printf("%s\n", jsonData)
}
