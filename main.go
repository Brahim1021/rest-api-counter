package main

import (
	"fmt"
	"strconv"

	"github.com/gin-gonic/gin"
	//"golang.org/x/telemetry/counter"
)

func main() {

	r := gin.Default()

	// r.GET("/ping", func(ctx *gin.Context) {
	// 	ctx.JSON(200, gin.H{
	// 		"message": "pong",
	// 	})
	// })

	// Inc1(counter)

	r.GET("current", func(ctx *gin.Context) {
		//Inc1(counter)
		ctx.JSON(200, gin.H{
			"value": Value(),
		})
	})
	r.GET("increment", func(ctx *gin.Context) {
		//Inc1(counter)
		ctx.JSON(200, gin.H{
			"value": Inc1(),
		})
	})
	r.GET("decrement", func(ctx *gin.Context) {
		//Inc1(counter)
		ctx.JSON(200, gin.H{
			"value": Dec1(),
		})
	})
	r.GET("reset", func(ctx *gin.Context) {
		//Inc1(counter)
		ctx.JSON(200, gin.H{
			"value": Reset(),
		})
	})

	r.GET("/add", func(ctx *gin.Context) {
		//Inc1(counter)
		val := ctx.Query("n")

		n, err := strconv.Atoi(val)
		fmt.Println(n)
		fmt.Println(val)
		if err != nil {
			ctx.JSON(404, gin.H{
				"message": "Ошибка",
			})
			return
		}

		//counter += n
		result := NewValueP(n)
		ctx.JSON(200, gin.H{
			"value": result,
		})
	})

	r.Run(":8090")
}

var counter int

func Inc1() int {
	counter = counter + 1
	return counter
}

func Dec1() int {
	counter = counter - 1
	return counter
}

func Reset() int {
	counter = 0
	return counter
}

func Value() int {
	return counter
}

func NewValueP(n int) int {
	counter = counter + n
	return counter
}
