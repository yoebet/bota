package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.GET("/ping", ping)
	r.GET("/tmpls", fetchTmpls)
	r.GET("/tmpls1", loadTmpls1)
	r.GET("/tmpls2", loadTmpls2)
	r.GET("/tmpls3", loadTmpls3)

	err := r.Run()
	if err != nil {
		return
	}
}

func ping(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "pong",
	})
}

func fetchTmpls(c *gin.Context) {
	resp, err := http.Get("https://testbird.online/api/strategy/grid/templates?symbol=ETH&mode=long")
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	fmt.Println("Response status:", resp.Status)

	//bufio.NewReader(resp.Body).WriteTo(c.Writer)
	byteData, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}

	err = os.WriteFile("./data/tmpls-resp.json", byteData, 0644)
	if err != nil {
		panic(err)
	}
	//reqBodyString := string(byteData)
	//c.String(http.StatusOK, reqBodyString)
	var dat map[string]interface{}
	if err = json.Unmarshal(byteData, &dat); err != nil {
		panic(err)
	}
	c.IndentedJSON(http.StatusOK, dat)
}

func loadTmpls1(c *gin.Context) {
	c.FileFromFS("tmpls.json", http.FileSystem(http.Dir("./data")))
}

func loadTmpls2(c *gin.Context) {
	c.File("./data/tmpls.json")
}

func loadTmpls3(c *gin.Context) {
	byteData, err := os.ReadFile("./data/tmpls.json")
	if err != nil {
		panic(err)
	}
	var dat []map[string]interface{}
	if err = json.Unmarshal(byteData, &dat); err != nil {
		panic(err)
	}
	c.IndentedJSON(http.StatusOK, dat)
}
