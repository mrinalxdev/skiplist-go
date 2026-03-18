package service

import (
	"encoding/json"
	"net/http"
	"skiplist-go/internal/skiplist"
	"strconv"
)

type LeaderboardService struct {
	sl *skiplist.SkipList
}

func NewLeaderboardService() *LeaderboardService {
	return &LeaderboardService{
		sl: skiplist.NewSkipList(),
	}
}


type InsertRequest struct {
	PlayerID string  `json:"player_id"`
	Score    float64 `json:"score"`
}

type RangeRequest struct {
	MinScore float64 `json:"min_score"`
	MaxScore float64 `json:"max_score"`
}

func (s *LeaderboardService) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/POST/insert", s.handleInsert)
	mux.HandleFunc("/GET/search", s.handleSearch)
	mux.HandleFunc("/POST/range", s.handleRange)
	mux.HandleFunc("/DELETE/delete", s.handleDelete)
}

func (s *LeaderboardService) handleInsert(w http.ResponseWriter, r *http.Request) {
	var req InsertRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	s.sl.Insert(req.Score, req.PlayerID)
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (s *LeaderboardService) handleSearch(w http.ResponseWriter, r *http.Request) {
	scoreStr := r.URL.Query().Get("score")
	score, err := strconv.ParseFloat(scoreStr, 64)
	if err != nil {
		http.Error(w, "invalid score", http.StatusBadRequest)
		return
	}
	val := s.sl.Search(score)
	json.NewEncoder(w).Encode(map[string]any{"value": val})
}

func (s *LeaderboardService) handleRange(w http.ResponseWriter, r *http.Request) {
	var req RangeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	
	var results []map[string]any
	s.sl.Range(req.MinScore, req.MaxScore, func(key float64, value any) {
		results = append(results, map[string]any{"score": key, "player": value})
	})
	
	json.NewEncoder(w).Encode(results)
}

func (s *LeaderboardService) handleDelete(w http.ResponseWriter, r *http.Request) {
	scoreStr := r.URL.Query().Get("score")
	score, err := strconv.ParseFloat(scoreStr, 64)
	if err != nil {
		http.Error(w, "invalid score", http.StatusBadRequest)
		return
	}
	deleted := s.sl.Delete(score)
	json.NewEncoder(w).Encode(map[string]bool{"deleted": deleted})
}