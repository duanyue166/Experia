package main

import (
	"log"
	"net/http"

	"experia/internal/workflow/execution"
	"flowforge/internal/workflow/httpapi"
	"flowforge/internal/workflow/service"
	wfstore "flowforge/internal/workflow/store"
)

func main() {
	store := wfstore.NewFileStore(workflowDataDir())
	execStore := wfstore.NewFileExecutionStore(executionDataPath())
	runner := execution.NewRunner()
	svc := service.New(store, execStore, runner)
	handler := httpapi.NewHandler(svc)

	log.Printf("workflow data dir: %s", workflowDataDir())
	log.Printf("execution data file: %s", executionDataPath())
	addr := ":8080"
	log.Printf("api server listening on %s", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatal(err)
	}
}
