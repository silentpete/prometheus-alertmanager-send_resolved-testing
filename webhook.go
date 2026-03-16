package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
)

func jsonHandler(w http.ResponseWriter, r *http.Request) {
	reqBody, err := ioutil.ReadAll(r.Body)
	if err != nil {
		fmt.Println("reading Body error message: ", err)
	}
	defer r.Body.Close()

	fmt.Println(string(reqBody), "\n")
}

func main() {
	http.HandleFunc("/", jsonHandler)
	http.ListenAndServe(":4567", nil)
}
