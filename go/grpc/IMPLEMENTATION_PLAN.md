# Idea Scorer: Implementation Plan

- [ ] **1. Create Service 1 — Gateway:** accept `POST /ideas/score` with `title`, `reach`, and `effort`; add `GET /criteria`. Return placeholder HTTP responses for now.
- [ ] **2. Define the protobuf contract:** add a `Scorer` service with `ScoreIdea` and `ListCriteria` RPCs. Define `ScoreIdeaRequest` (`title: string`, `reach: int32`, `effort: int32`), `ScoreIdeaResponse` (`score: int32`, `verdict: string`), an empty `ListCriteriaRequest`, and criteria name/description types. Generate Go code.
- [ ] **3. Create Service 2 — Scorer:** run a gRPC server and implement `ScoreIdea` so it prints the received title, reach, and effort to the console. Return a placeholder response.
- [ ] **4. Send a request from Service 1 to Service 2:** add a gRPC client to Gateway and forward the `POST /ideas/score` data to Scorer's `ScoreIdea` method.
- [ ] **5. Return the response from Service 2:** have Scorer return a score and verdict; make Gateway return that response to the HTTP caller as JSON.
- [ ] **6. Connect the criteria request:** implement Scorer's `ListCriteria` response and make Gateway's `GET /criteria` call it and return the criteria as JSON.
- [ ] **7. Add the scoring rules in Scorer:** validate that reach and effort are in `1..10`; calculate `score = (reach * 10) / effort` using integer division; return `take` for scores `>= 15`, `drop` for scores `< 5`, and `later` otherwise.
- [ ] **8. Handle errors in Gateway:** map gRPC `InvalidArgument` to HTTP 400, and return HTTP 502 or 503 if Scorer is unavailable.
- [ ] **9. Run both services separately and manually check:** a successful score request, `GET /criteria`, and invalid values such as `reach = 0` and `effort = 11`.
