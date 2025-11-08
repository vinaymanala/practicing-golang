package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

const serverPort = 3333

func getRoot(w http.ResponseWriter, r *http.Request) {
	fmt.Printf("server: %s\n", r.Method)
	fmt.Printf("server: query id: %s\n", r.URL.Query().Get("id"))
	fmt.Printf("server: content-type: %s\n", r.Header.Get("content-type"))
	fmt.Printf("server: headers:\n")
	for headerName, headerValue := range r.Header {
		fmt.Printf("\t%s = %s\n", headerName, strings.Join(headerValue, ", "))
	}
	reqBody, err := io.ReadAll(r.Body)
	if err != nil {
		fmt.Printf("server: could not read request body: %s\n", err)
	}
	fmt.Printf("server: request body: %s\n", reqBody)
	fmt.Fprintf(w, `{"message": "hello!"}`)
	time.Sleep(35 * time.Second)
}

func main() {
	go func() {
		mux := http.NewServeMux()
		mux.HandleFunc("/", getRoot)

		server := http.Server{
			Addr:    fmt.Sprintf(":%d", serverPort),
			Handler: mux,
		}
		if err := server.ListenAndServe(); err != nil {
			if !errors.Is(err, http.ErrServerClosed) {
				fmt.Printf("error running the http server: %s\n", err)
			}
		}
	}()
	time.Sleep(100 * time.Millisecond)

	jsonBody := []byte(`{"client_message":"hello, server!"}`)
	bodyReader := bytes.NewReader(jsonBody)
	requestURL := fmt.Sprintf("http://localhost:%d?id=1234", serverPort)

	req, err := http.NewRequest(http.MethodPost, requestURL, bodyReader)
	if err != nil {
		fmt.Printf("erro making http request: %s\n", err)
		os.Exit(1)
	}

	req.Header.Set("Content-Type", "application/json")

	client := http.Client{
		Timeout: 30 * time.Second,
	}

	res, err := client.Do(req)
	if err != nil {
		fmt.Printf("client: could create request: %s\n", err)
		os.Exit(1)
	}
	fmt.Printf("Client got response! \n")
	fmt.Printf("Client status code: %d\n", res.StatusCode)

	resBody, err := io.ReadAll(res.Body)
	if err != nil {
		fmt.Printf("Client: could not read response body: %s\n", err)
		os.Exit(1)
	}
	time.Sleep(time.Duration(1) * time.Second)
	fmt.Printf("client: response body: %s\n", resBody)
}
