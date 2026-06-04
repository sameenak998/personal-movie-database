package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"

	_ "github.com/duckdb/duckdb-go/v2"
)

type Movie struct {
	ID   int32
	Name string
	Year int32
	Rank float32
}

type GenreRating struct {
	Genre      string
	MovieCount int32
	AvgRating  float32
}

type TopRatedMovie struct {
	Name       string
	Year       int32
	Rank       float32
	Genres     string
	ActorCount int32
}

type ActorMovies struct {
	Actor  string
	Rank   float32
	Role   string
	Movies int32
}

func main() {
	// Get the directory of the executable
	exePath, err := os.Executable()
	if err != nil {
		log.Fatal("Failed to get executable path:", err)
	}
	dbPath := filepath.Join(filepath.Dir(exePath), "movie_database.db")

	// Try current directory if executable path doesn't work
	if _, err := os.Stat(dbPath); err != nil {
		dbPath = filepath.Join(".", "movie_database.db")
	}

	// Connect to DuckDB database
	db, err := sql.Open("duckdb", dbPath)
	if err != nil {
		log.Fatalf("Failed to open database: %v\nLooking for: %s\n", err, dbPath)
	}
	defer db.Close()

	fmt.Println("Connected to DuckDB movie database!")
	fmt.Println(fmt.Sprintf("Database path: %s\n", dbPath))

	// Check if tables exist
	err = verifyTables(db)
	if err != nil {
		log.Fatal("Database verification failed:", err)
	}

	// Run queries
	fmt.Println("\n========== QUERY 1: Top Genres by Average Rating ==========")
	queryTopGenres(db)

	fmt.Println("\n========== QUERY 2: Top Rated Movies (Rank >= 8.0) ==========")
	queryTopRatedMovies(db)

	fmt.Println("\n========== QUERY 3: Movies by Decade ==========")
	queryMoviesByDecade(db)

	fmt.Println("\n========== QUERY 4: Most Prolific Actors ==========")
	queryProlificActors(db)

	fmt.Println("\n========== QUERY 5: Genre Distribution ==========")
	queryGenreDistribution(db)

	fmt.Println("\n========== QUERY 6: High-Rating Movies with Genres ==========")
	queryHighRatingWithGenres(db)
}

func verifyTables(db *sql.DB) error {
	tables := []string{"movies", "genres", "actors", "roles"}

	for _, table := range tables {
		var count int
		err := db.QueryRow(fmt.Sprintf("SELECT COUNT(*) FROM %s", table)).Scan(&count)
		if err != nil {
			return fmt.Errorf("table %s not found or empty: %v", table, err)
		}
		fmt.Printf("✓ Table '%s' exists with %d rows\n", table, count)
	}
	return nil
}

// Query 1: Top genres by average rating
func queryTopGenres(db *sql.DB) {
	query := `
		SELECT 
			g.genre,
			COUNT(DISTINCT g.movie_id) as movie_count,
			ROUND(AVG(m.rank), 2) as avg_rating
		FROM genres g
		JOIN movies m ON g.movie_id = m.movie_id
		GROUP BY g.genre
		ORDER BY avg_rating DESC
		LIMIT 15
	`

	rows, err := db.Query(query)
	if err != nil {
		log.Printf("Query error: %v\n", err)
		return
	}
	defer rows.Close()

	fmt.Printf("%-20s %-15s %-15s\n", "Genre", "Movie Count", "Avg Rating")
	fmt.Println(string(make([]byte, 50)))

	for rows.Next() {
		var genre GenreRating
		err := rows.Scan(&genre.Genre, &genre.MovieCount, &genre.AvgRating)
		if err != nil {
			log.Printf("Scan error: %v\n", err)
			continue
		}
		fmt.Printf("%-20s %-15d %-15.2f\n", genre.Genre, genre.MovieCount, genre.AvgRating)
	}
}

// Query 2: Top rated movies with their genres
func queryTopRatedMovies(db *sql.DB) {
	query := `
		WITH top_movies AS (
			SELECT 
				m.movie_id,
				m.name,
				m.year,
				m.rank,
				STRING_AGG(DISTINCT g.genre, ', ') as genres,
				COUNT(DISTINCT r.actor_id) as actor_count
			FROM movies m
			LEFT JOIN genres g ON m.movie_id = g.movie_id
			LEFT JOIN roles r ON m.movie_id = r.movie_id
			WHERE m.rank >= 8.0
			GROUP BY m.movie_id, m.name, m.year, m.rank
		)
		SELECT name, year, rank, genres, actor_count
		FROM top_movies
		ORDER BY rank DESC
		LIMIT 15
	`

	rows, err := db.Query(query)
	if err != nil {
		log.Printf("Query error: %v\n", err)
		return
	}
	defer rows.Close()

	fmt.Printf("%-40s %-6s %-6s %-30s %-8s\n", "Movie Name", "Year", "Rank", "Genres", "Actors")
	fmt.Println(string(make([]byte, 90)))

	for rows.Next() {
		var movie TopRatedMovie
		err := rows.Scan(&movie.Name, &movie.Year, &movie.Rank, &movie.Genres, &movie.ActorCount)
		if err != nil {
			log.Printf("Scan error: %v\n", err)
			continue
		}

		// Truncate long strings for display
		name := truncate(movie.Name, 40)
		genres := truncate(movie.Genres, 30)

		fmt.Printf("%-40s %-6d %-6.1f %-30s %-8d\n",
			name, movie.Year, movie.Rank, genres, movie.ActorCount)
	}
}

// Query 3: Movies by decade
func queryMoviesByDecade(db *sql.DB) {
	query := `
		SELECT 
			(year / 10) * 10 as decade,
			COUNT(*) as movie_count,
			ROUND(AVG(rank), 2) as avg_rating,
			MIN(rank) as min_rating,
			MAX(rank) as max_rating
		FROM movies
		GROUP BY (year / 10) * 10
		ORDER BY decade DESC
	`

	rows, err := db.Query(query)
	if err != nil {
		log.Printf("Query error: %v\n", err)
		return
	}
	defer rows.Close()

	fmt.Printf("%-10s %-15s %-15s %-15s %-15s\n", "Decade", "Count", "Avg Rating", "Min", "Max")
	fmt.Println(string(make([]byte, 70)))

	for rows.Next() {
		var decade, count int32
		var avgRating, minRating, maxRating float32
		err := rows.Scan(&decade, &count, &avgRating, &minRating, &maxRating)
		if err != nil {
			log.Printf("Scan error: %v\n", err)
			continue
		}
		fmt.Printf("%-10d %-15d %-15.2f %-15.2f %-15.2f\n",
			decade, count, avgRating, minRating, maxRating)
	}
}

// Query 4: Most prolific actors
func queryProlificActors(db *sql.DB) {
	query := `
		SELECT 
			CONCAT(a.first_name, ' ', a.last_name) as actor_name,
			COUNT(DISTINCT r.movie_id) as movie_count,
			ROUND(AVG(m.rank), 2) as avg_movie_rating
		FROM actors a
		JOIN roles r ON a.actor_id = r.actor_id
		JOIN movies m ON r.movie_id = m.movie_id
		GROUP BY a.actor_id, a.first_name, a.last_name
		ORDER BY movie_count DESC
		LIMIT 20
	`

	rows, err := db.Query(query)
	if err != nil {
		log.Printf("Query error: %v\n", err)
		return
	}
	defer rows.Close()

	fmt.Printf("%-30s %-15s %-15s\n", "Actor Name", "Movie Count", "Avg Rating")
	fmt.Println(string(make([]byte, 60)))

	for rows.Next() {
		var actorName string
		var movieCount int32
		var avgRating float32
		err := rows.Scan(&actorName, &movieCount, &avgRating)
		if err != nil {
			log.Printf("Scan error: %v\n", err)
			continue
		}
		fmt.Printf("%-30s %-15d %-15.2f\n", actorName, movieCount, avgRating)
	}
}

// Query 5: Genre distribution
func queryGenreDistribution(db *sql.DB) {
	query := `
		SELECT 
			genre,
			COUNT(DISTINCT movie_id) as movie_count,
			ROUND(COUNT(DISTINCT movie_id) * 100.0 / 
				(SELECT COUNT(DISTINCT movie_id) FROM genres), 2) as percentage
		FROM genres
		GROUP BY genre
		ORDER BY movie_count DESC
	`

	rows, err := db.Query(query)
	if err != nil {
		log.Printf("Query error: %v\n", err)
		return
	}
	defer rows.Close()

	fmt.Printf("%-20s %-15s %-15s\n", "Genre", "Count", "Percentage")
	fmt.Println(string(make([]byte, 50)))

	for rows.Next() {
		var genre string
		var count int32
		var percentage float32
		err := rows.Scan(&genre, &count, &percentage)
		if err != nil {
			log.Printf("Scan error: %v\n", err)
			continue
		}
		fmt.Printf("%-20s %-15d %-14.1f%%\n", genre, count, percentage)
	}
}

// Query 6: Complex JOIN - Highest rated movies with genres and actors
func queryHighRatingWithGenres(db *sql.DB) {
	query := `
		SELECT 
			m.name,
			m.rank,
			g.genre,
			CONCAT(a.first_name, ' ', a.last_name) as actor_name,
			r.role
		FROM movies m
		LEFT JOIN genres g ON m.movie_id = g.movie_id
		LEFT JOIN roles r ON m.movie_id = r.movie_id
		LEFT JOIN actors a ON r.actor_id = a.actor_id
		WHERE m.rank >= 8.5
		ORDER BY m.rank DESC, m.name, g.genre, a.last_name
		LIMIT 30
	`

	rows, err := db.Query(query)
	if err != nil {
		log.Printf("Query error: %v\n", err)
		return
	}
	defer rows.Close()

	fmt.Printf("%-35s %-6s %-15s %-25s %-20s\n", "Movie", "Rank", "Genre", "Actor", "Role")
	fmt.Println(string(make([]byte, 100)))

	for rows.Next() {
		var movie string
		var rank float32
		var genre, actor, role sql.NullString

		err := rows.Scan(&movie, &rank, &genre, &actor, &role)
		if err != nil {
			log.Printf("Scan error: %v\n", err)
			continue
		}

		genreStr := "-"
		if genre.Valid {
			genreStr = genre.String
		}
		actorStr := "-"
		if actor.Valid {
			actorStr = actor.String
		}
		roleStr := "-"
		if role.Valid {
			roleStr = role.String
		}

		movie = truncate(movie, 35)
		actorStr = truncate(actorStr, 25)
		roleStr = truncate(roleStr, 20)

		fmt.Printf("%-35s %-6.1f %-15s %-25s %-20s\n", movie, rank, genreStr, actorStr, roleStr)
	}
}

// Helper function to truncate long strings
func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}
