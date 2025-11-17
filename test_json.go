package main

import (
	"encoding/json"
	"fmt"
	"go-rest-api/model/web"
)

func main() {
	response := web.WebResponse{
		Code:   200,
		Status: "success",
		Data:   nil,
	}
	
	jsonBytes, err := json.Marshal(response)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	
	fmt.Println("JSON output:", string(jsonBytes))
}
