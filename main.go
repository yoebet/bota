package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"main/bsc"
	"main/db"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

var tmplsUrl = "https://testbird.online/api/strategy/grid/templates?symbol=ETH&mode=long"

func main() {
	//r := gin.Default()
	//
	//r.GET("/ping", ping)
	//r.GET("/tmpls-fetch", fetchTmpls)
	//r.GET("/tmpls-fetch2", fetchTmpls2)
	//r.GET("/tmpls-fetch-save", fetchSaveTmpls)
	//r.GET("/tmpls1", loadTmpls1)
	//r.GET("/tmpls2", loadTmpls2)
	//r.GET("/tmpls3", loadTmpls3)
	//r.GET("/testdb", md)
	//
	//err := r.Run()
	//if err != nil {
	//	return
	//}

	//db.TestDB()

	//jobs.SetupJobs()

	bsc.TestBsc()
}

func ping(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "pong",
	})
}

func fetchTmpls(c *gin.Context) {
	resp, err := http.Get(tmplsUrl)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	fmt.Println("Response status:", resp.Status)
	bufio.NewReader(resp.Body).WriteTo(c.Writer)
}

func fetchTmpls2(c *gin.Context) {
	resp, err := http.Get(tmplsUrl)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()
	var dat map[string]interface{}
	err = json.NewDecoder(resp.Body).Decode(&dat)
	if err != nil {
		panic(err)
	}
	c.IndentedJSON(http.StatusOK, dat)
}

func fetchSaveTmpls(c *gin.Context) {
	resp, err := http.Get(tmplsUrl)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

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

func md(c *gin.Context) {
	db.TestDB()
}
