// Command port-semver-go is a line-oriented JSON bridge used by the Python
// differential fuzz harness (fuzz/differential_fuzz.py). One JSON request
// per line on stdin, one JSON response per line on stdout. Keeping the
// process alive and piping many cases through it (rather than spawning a
// process per test case) matters on slow hardware.
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"

	"port-semver-go/semver"
)

type request struct {
	Op      string `json:"op"`
	Version string `json:"version,omitempty"`
	A       string `json:"a,omitempty"`
	B       string `json:"b,omitempty"`
	Token   string `json:"token,omitempty"`
	Part    string `json:"part,omitempty"`
}

type response struct {
	Ok         bool   `json:"ok"`
	Error      string `json:"error,omitempty"`
	Major      uint64 `json:"major"`
	Minor      uint64 `json:"minor"`
	Patch      uint64 `json:"patch"`
	Prerelease string `json:"prerelease,omitempty"`
	Build      string `json:"build,omitempty"`
	Compare    int    `json:"compare,omitempty"`
	Result     string `json:"result,omitempty"`
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	writer := bufio.NewWriter(os.Stdout)
	defer writer.Flush()

	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}
		var req request
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			writeResp(writer, response{Ok: false, Error: "bad json: " + err.Error()})
			continue
		}
		writeResp(writer, handle(req))
	}
}

func writeResp(w *bufio.Writer, r response) {
	b, err := json.Marshal(r)
	if err != nil {
		fmt.Fprintln(os.Stderr, "marshal error:", err)
		return
	}
	w.Write(b)
	w.WriteByte('\n')
	w.Flush()
}

func handle(req request) response {
	switch req.Op {
	case "parse":
		v, err := semver.Parse(req.Version)
		if err != nil {
			return response{Ok: false, Error: err.Error()}
		}
		return response{Ok: true, Major: v.Major, Minor: v.Minor, Patch: v.Patch,
			Prerelease: v.Prerelease, Build: v.Build}

	case "compare":
		va, erra := semver.Parse(req.A)
		vb, errb := semver.Parse(req.B)
		if erra != nil {
			return response{Ok: false, Error: erra.Error()}
		}
		if errb != nil {
			return response{Ok: false, Error: errb.Error()}
		}
		return response{Ok: true, Compare: va.Compare(vb)}

	case "bump_major":
		v, err := semver.Parse(req.Version)
		if err != nil {
			return response{Ok: false, Error: err.Error()}
		}
		return response{Ok: true, Result: v.BumpMajor().String()}

	case "bump_minor":
		v, err := semver.Parse(req.Version)
		if err != nil {
			return response{Ok: false, Error: err.Error()}
		}
		return response{Ok: true, Result: v.BumpMinor().String()}

	case "bump_patch":
		v, err := semver.Parse(req.Version)
		if err != nil {
			return response{Ok: false, Error: err.Error()}
		}
		return response{Ok: true, Result: v.BumpPatch().String()}

	case "bump_prerelease":
	 	 v, err := semver.Parse(req.Version)
		 if err != nil {
		  return response{Ok: false, Error: err.Error()}
		 }
		 return response{Ok: true, Result: v.BumpPrerelease(req.Token).String()}
	
	 case "bump_build":
		 v, err := semver.Parse(req.Version)
		 if err != nil {
		  return response{Ok: false, Error: err.Error()}
		 }
		 return response{Ok: true, Result: v.BumpBuild(req.Token).String()}

	case "next_version":
	  v, err := semver.Parse(req.Version)
	  if err != nil {
	   return response{Ok: false, Error: err.Error()}
	  }
	  nv, err := v.NextVersion(req.Part, req.Token)
	  if err != nil {
	   return response{Ok: false, Error: err.Error()}
	  }
	  return response{Ok: true, Result: nv.String()}
	
	case "is_valid":
		return response{Ok: true, Result: fmt.Sprintf("%v", semver.IsValid(req.Version))}

	default:
		return response{Ok: false, Error: "unknown op: " + req.Op}
	}
}
