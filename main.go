package main

import (
	"acoprof/database"
	"fmt"
)

func main() {
	database.InitMongoDB()
	fmt.Println("f")
}
