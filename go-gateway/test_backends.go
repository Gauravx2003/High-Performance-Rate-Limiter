package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
)

func runBackend(port string) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Printf("[Backend %s] Handled request\n", port)
		fmt.Fprintf(w, "Hello from backend %s!\n", port)
	})

	fmt.Printf("Starting mock backend on :%s\n", port)
	http.ListenAndServe(":"+port, mux)
}

func main() {
	go runBackend("5001")
	go runBackend("5002")

	fmt.Println("Backends started. Press Enter to send 12 requests to the Gateway...")
	fmt.Scanln()

	for i := 1; i <= 12; i++ {
		resp, err := http.Get("http://localhost:8080/")
		if err != nil {
			fmt.Printf("Request %d Failed: %v\n", i, err)
			continue
		}
		
		body, _ := ioutil.ReadAll(resp.Body)
		resp.Body.Close()
		
		if resp.StatusCode == 200 {
			fmt.Printf("Request %d (Success): %s", i, string(body))
		} else {
			fmt.Printf("Request %d (Blocked): Status %d %s\n", i, resp.StatusCode, string(body))
		}
	}
}
