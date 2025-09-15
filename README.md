# chromem-go-demo

⚡ Tiny POC showing how to use [chromem-go](https://github.com/philippgille/chromem-go) as an **embedded vector database** inside a Go microservice.

This demo:
- Embeds log messages into vectors (using [Ollama](https://ollama.com/) locally .
- Stores them in-process with `chromem-go` (no external DB needed).
- Runs a semantic query (`show errors related to database timeouts or high load`) and returns the most relevant logs.
- Exports the DB snapshot to a file for persistence.

---

## 📦 Setup

```bash
# Clone and enter
git clone https://github.com/ravirajdarisi/chromem-go-demo.git
cd chromem-go-demo

# Init Go modules
go mod tidy


#on local machine
ollama pull nomic-embed-text
export OLLAMA_URL=http://localhost:11434/api
go run main.go


#sample output
=== Query: show errors related to database timeouts or high load ===
#1  id=log-3  sim=0.9123  service=payments  level=error
    database timeout on SELECT in Postgres during high load

#2  id=log-4  sim=0.8721  service=gateway  level=info
    request latency increased after deployment; suspect Rayleigh-like spike

#3  id=log-1  sim=0.8114  service=gateway  level=error
    panic: nil pointer dereference in handler /pay at gateway service
