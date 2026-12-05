package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"time"
)

func main() {
	address := flag.String("addr", "127.0.0.1:18473", "listen address")
	flag.Parse()

	http.HandleFunc("/v1/chat/completions", func(writer http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost {
			http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		writer.Header().Set("Content-Type", "text/event-stream")
		writer.Header().Set("Cache-Control", "no-cache")
		writer.WriteHeader(http.StatusOK)

		chunks := []string{
			"**真实链路**\n\n",
			"- OpenAI 兼容接口\n",
			"- 流式响应正常",
		}
		for _, chunk := range chunks {
			_, _ = fmt.Fprintf(
				writer,
				"data: {\"choices\":[{\"delta\":{\"content\":%q}}]}\n\n",
				chunk,
			)
			if flusher, ok := writer.(http.Flusher); ok {
				flusher.Flush()
			}
			time.Sleep(180 * time.Millisecond)
		}
		_, _ = fmt.Fprint(writer, "data: [DONE]\n\n")
	})

	log.Printf("mock OpenAI-compatible server listening on http://%s/v1", *address)
	if err := http.ListenAndServe(*address, nil); err != nil {
		log.Fatal(err)
	}
}
