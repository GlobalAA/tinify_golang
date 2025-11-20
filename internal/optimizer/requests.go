package optimizer

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"sync"
)

func (o *Optimizer) fileSpeedUp(files []string) {
	cpuCores := runtime.NumCPU()
	maxChunks := cpuCores * 2

	var tokens sync.Map
	var token string = o.Config.Tokens[0]
	var token_mu sync.Mutex

	var m sync.Map
	var wg sync.WaitGroup
	var sem chan struct{} = make(chan struct{}, maxChunks)

	for idx, file := range files {

		if _, loaded := m.LoadOrStore(file, true); loaded {
			continue
		}

		wg.Add(1)

		go func(file string, idx int) {
			sem <- struct{}{}
			defer func() { <-sem }()
			defer wg.Done()

			img, err := os.Open(file)

			if err != nil {
				fmt.Println(err)
				return
			}

			defer img.Close()

			body, err := os.ReadFile(file)
			if err != nil {
				fmt.Println(err)
				return
			}

			token_mu.Lock()
			defer token_mu.Unlock()

			actual, _ := tokens.LoadOrStore(token, 0)

			count := actual.(int)
			defer tokens.Store(token, count+1)

			if count >= o.Config.MaxPeerToken {
				for _, t := range o.Config.Tokens {
					if data, _ := tokens.LoadOrStore(t, 0); data.(int) < o.Config.MaxPeerToken {
						token = t
						break
					}
				}
			}

			req, err := http.NewRequest("POST", "https://api.tinify.com/shrink", bytes.NewReader(body))

			if err != nil {
				fmt.Println(err)
				return
			}

			auth := base64.StdEncoding.EncodeToString([]byte("api:" + token))
			req.Header.Set("Authorization", "Basic "+auth)
			req.Header.Set("Content-Type", "application/octet-stream")

			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				fmt.Println(err)
				return
			}

			b, err := io.ReadAll(resp.Body)
			if err != nil {
				fmt.Println(err)
				return
			}

			if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
				fmt.Printf("Tinify error: %s -> %s", resp.Status, string(b))
				return
			}
			defer resp.Body.Close()

			var response createdResponse

			err = json.Unmarshal(b, &response)
			if err != nil {
				fmt.Println(err)
				return
			}

			file_request, err := http.NewRequest("GET", response.Output.Url, nil)
			if err != nil {
				fmt.Println(err)
				return
			}

			resp, err = http.DefaultClient.Do(file_request)
			if err != nil {
				fmt.Println(err)
				return
			}

			defer resp.Body.Close()

			b, err = io.ReadAll(resp.Body)
			if err != nil {
				fmt.Println(err)
				return
			}

			err = os.WriteFile(file, b, 0644)
			if err != nil {
				fmt.Println(err)
				return
			}
			fmt.Printf("Optimized file [%d/%d]: %s\n", idx+1, len(files), file)
		}(file, idx)
	}
	wg.Wait()
}
