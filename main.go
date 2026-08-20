// Command smith-lnet is the RF lumped L-section matching toolkit. It
// serves a Web console and a small CLI.
//
// CLI:
//
//	smith-lnet -match example/50to200.json     match a spec and print solutions
//	smith-lnet -gamma gamma-req.json           compute a reflection coefficient
//	smith-lnet -http :8080                     serve the Web console
package main

import (
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"

	"smith-lnet/internal/impedance"
	"smith-lnet/internal/match"
)

//go:embed web
var webFS embed.FS

//go:embed example/50to200.json
var exampleJSON []byte

func main() {
	httpAddr := flag.String("http", "", "serve the web console on this address (e.g. :8080)")
	matchFile := flag.String("match", "", "match a spec JSON file and print every solution")
	gammaFile := flag.String("gamma", "", "compute Γ for a {zl,z0} JSON file and print it")
	flag.Parse()

	switch {
	case *httpAddr != "":
		if err := serveHTTP(*httpAddr); err != nil {
			log.Fatal(err)
		}
	case *matchFile != "":
		if err := runMatchCLI(*matchFile); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	case *gammaFile != "":
		if err := runGammaCLI(*gammaFile); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	default:
		flag.Usage()
		os.Exit(2)
	}
}

func runMatchCLI(path string) error {
	sp, err := impedance.LoadFile(path)
	if err != nil {
		return err
	}
	sols, err := match.Design(sp, match.Topology(sp.Topology))
	if err != nil {
		return err
	}
	fmt.Println(sp)
	for i, s := range sols {
		fmt.Printf("solution %d:\n", i+1)
		fmt.Print(s.Describe())
	}
	return nil
}

func runGammaCLI(path string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	zl, z0, err := impedance.ParseGammaRequest(data)
	if err != nil {
		return err
	}
	g, err := impedance.Gamma(zl, z0)
	if err != nil {
		return err
	}
	fmt.Print(g.String())
	return nil
}

type errorBody struct {
	Error string `json:"error"`
}

type matchResponse struct {
	Solutions []match.Solution `json:"solutions"`
	Error     string           `json:"error,omitempty"`
}

type gammaResponse struct {
	Gamma impedance.Reflection `json:"gamma"`
	Chart impedance.Chart      `json:"chart"`
}

func handleGamma(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, errorBody{Error: "method not allowed"})
		return
	}
	body, err := readBody(r, 1<<20)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody{Error: err.Error()})
		return
	}
	zl, z0, err := impedance.ParseGammaRequest(body)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody{Error: err.Error()})
		return
	}
	g, err := impedance.Gamma(zl, z0)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody{Error: err.Error()})
		return
	}
	chart, err := impedance.BuildChart(zl, z0)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, errorBody{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, gammaResponse{Gamma: g, Chart: chart})
}

func handleMatch(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, matchResponse{Error: "method not allowed"})
		return
	}
	body, err := readBody(r, 1<<20)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, matchResponse{Error: err.Error()})
		return
	}
	sp, err := impedance.LoadBytes(body)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, matchResponse{Error: err.Error()})
		return
	}
	sols, err := match.Design(sp, match.Topology(sp.Topology))
	if err != nil {
		writeJSON(w, http.StatusUnprocessableEntity, matchResponse{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, matchResponse{Solutions: sols})
}

func handleExample(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	writeJSON(w, http.StatusOK, json.RawMessage(exampleJSON))
}

func serveHTTP(addr string) error {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/gamma", handleGamma)
	mux.HandleFunc("/api/match", handleMatch)
	mux.HandleFunc("/api/example", handleExample)
	sub, err := fs.Sub(webFS, "web")
	if err != nil {
		return err
	}
	mux.Handle("/", http.FileServer(http.FS(sub)))
	log.Printf("smith-lnet web console on http://localhost%s", addr)
	return http.ListenAndServe(addr, mux)
}

func readBody(r *http.Request, max int64) ([]byte, error) {
	if r.Body == nil {
		return nil, fmt.Errorf("empty request body")
	}
	defer r.Body.Close()
	if r.ContentLength > max {
		return nil, fmt.Errorf("request body too large")
	}
	data, err := io.ReadAll(io.LimitReader(r.Body, max+1))
	if err != nil {
		return nil, fmt.Errorf("read body: %w", err)
	}
	if int64(len(data)) > max {
		return nil, fmt.Errorf("request body too large")
	}
	if len(data) == 0 {
		return nil, fmt.Errorf("empty request body")
	}
	return data, nil
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write response: %v", err)
	}
}
