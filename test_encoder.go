package main

import (
	"bytes"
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
	
	var buf bytes.Buffer
	encoder := json.NewEncoder(&buf)
	err := encoder.Encode(response)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	
	fmt.Println("Encoder output:", buf.String())
}
