package main

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	dir := os.Getenv("UPLOAD_DIR")
	if dir == "" {
		fmt.Println("UPLOAD_DIR not set")
		os.Exit(1)
	}

	http.HandleFunc("POST /have", func(w http.ResponseWriter, r *http.Request) {
		fmt.Print("Asked if I have ")
		sum := strings.TrimSpace(r.URL.Query().Get("sha256"))
		if sum == "" {
			fmt.Println("empty sha256 lol, error")
			http.Error(w, "missing sha256", http.StatusBadRequest)
			return
		}
		fmt.Print(sum)
		ents, err := os.ReadDir(dir)
		if err != nil {
			fmt.Println(", but I couldn't read the directory, error:", err)
			http.Error(w, "can't read dir", http.StatusInternalServerError)
			return
		}
		for _, e := range ents {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".sha256") {
				continue
			}
			b, err := os.ReadFile(filepath.Join(dir, e.Name()))
			if err == nil && strings.TrimSpace(string(b)) == sum {
				data := filepath.Join(dir, strings.TrimSuffix(e.Name(), ".sha256"))
				if _, err := os.Stat(data); err != nil {
					fmt.Println(" - MISS, there's a stray", e.Name())
					_ = os.Remove(filepath.Join(dir, e.Name()))
					w.Write([]byte("MISS"))
					return
				}
				fmt.Println(" - HIT,", e.Name())
				w.Write([]byte("HIT"))
				return
			}
		}
		fmt.Println(" - MISS")
		w.Write([]byte("MISS"))
	})

	http.HandleFunc("POST /upload", func(w http.ResponseWriter, r *http.Request) {
		fmt.Print("Receiving ")
		name := filepath.Base(r.URL.Query().Get("name"))
		sum := strings.TrimSpace(r.URL.Query().Get("sha256"))
		if name == "" || sum == "" {
			fmt.Println("bad query lol, error")
			http.Error(w, "bad query", http.StatusBadRequest)
			return
		}
		fmt.Printf("%s with sum %s", name, sum)
		dst := filepath.Join(dir, name)
		tmp := dst + ".part"
		f, err := os.Create(tmp)
		if err != nil {
			fmt.Println(", but I couldn't create the file, error:", err)
			http.Error(w, "create", http.StatusInternalServerError)
			return
		}
		_, err = io.Copy(f, r.Body)
		_ = f.Close()
		if err != nil {
			fmt.Println(", but I couldn't copy the stream, error:", err)
			_ = os.Remove(tmp)
			http.Error(w, "copy", http.StatusBadRequest)
			return
		}
		if err := os.Rename(tmp, dst); err != nil {
			fmt.Println(", but I couldn't rename the file, error:", err)
			_ = os.Remove(tmp)
			http.Error(w, "rename", http.StatusInternalServerError)
			return
		}
		if err := os.WriteFile(dst+".sha256", []byte(sum), 0o644); err != nil {
			fmt.Println(", but I couldn't write the sum, error:", err)
			_ = os.Remove(dst)
			http.Error(w, "write sum", http.StatusInternalServerError)
			return
		}
		fmt.Println()
		w.Write([]byte("OK"))
	})

	fmt.Println("Starting...")
	http.ListenAndServe(":8080", nil)
}
