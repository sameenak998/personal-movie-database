# Movie Database Project

A movie database built with Python and Go that lets you explore movies, ratings, actors, and genres from 2000-2004.

## What's Inside

**4 data files** (movies, genres, actors, roles) → **Python script** → **DuckDB database** → **Go application**

The system contains:
- 11,502 movies
- 130,002 actors  
- 203,027 actor roles
- 19 different genres

## Files

- `setup_database.py` - Creates and populates the database
- `main.go` - The application that queries the database
- `movie_database.db` - The actual database file (16 MB)
- `README.md` - This file

## Quick Start

### 1. Create the Database

```bash
python3 setup_database.py
```

This reads the CSV files and creates `movie_database.db`.

### 2. Run the Application

```bash
./movie-app
```

This runs 6 different analyses of the database and shows results in tables.

## Why These Tools?

- **Python** - Quick data processing and loading
- **DuckDB** - Fast queries, works locally, no server needed  
- **Go** - Reliable applications that run quickly

## Database Structure

Simple, organized tables:

- **movies**: Film title, year, and IMDb rating
- **genres**: What genre each movie belongs to  
- **actors**: Actor name and gender
- **roles**: Which actors appeared in which movies

Everything connects together so you can ask questions like:
- "What actors appear in high-rated movies?"
- "Which genres get the best ratings?"
- "Who are the most prolific actors?"

## What the Program Does

The application runs 6 analyses:

1. **Top Genres by Rating** - Which genres are highest quality?
2. **Top Rated Movies** - Best movies (8.0+ rating) with cast info
3. **Movies by Decade** - How did quality change over the years?
4. **Most Prolific Actors** - Actors in the most movies
5. **Genre Distribution** - Breakdown of all genres
6. **Detailed Movie Info** - High-rated movies with full details

## Example Results

**Top-rated genres:**
- Documentary: 6.98 average rating ⭐
- Short films: 6.84 average
- War films: 6.64 average
- Drama: 6.27 average

**Most common genres:**
- Drama: 44% of movies
- Comedy: 32% of movies
- Short films: 20% of movies

**Most prolific actor:**
- Johnny Lever: appears in 46 movies

## Building a Personal Movie Collection

This database could be extended to track:
- **Movies you own** - DVDs, Blu-rays, digital copies
- **Storage location** - Where you keep each movie
- **Your personal ratings** - Different from IMDb
- **Watch count** - How many times you've watched it
- **Watchlist** - Movies you want to watch

Example queries:
- "Show me my top-rated drama movies I own on Blu-ray"
- "What movies should I watch next from my wishlist?"
- "Which actors are in my collection the most?"

Create a new table to track movies you own:

```sql
CREATE TABLE personal_collection (
    collection_id INT PRIMARY KEY,
    movie_id INT NOT NULL,
    format VARCHAR (e.g., 'DVD', 'Blu-ray', '4K', 'Streaming'),
    location VARCHAR (e.g., 'Disney+', 'Amazon Prime Video', 'HBO Max', 'Netflix'),
    personal_rating FLOAT (0-10 scale),
    purchase_date DATE,
    FOREIGN KEY (movie_id) REFERENCES movies(movie_id)
);
```

### Example: Personal Collection

You have access to these movies on streaming services:

| Movie | Format | Where to Find | Your Rating | IMDb Rating |
|-------|--------|-------------------|-------------|-------------|
| Soul (Pixar) | Streaming | Disney+ | 9.5 | 8.0 |
| Wicked | Streaming | Amazon Prime Video | 9.0 | - |
| Interstellar | Streaming | Amazon Prime Video | 9.8 | 8.6 |
| La La Land | Streaming | Netflix | 9.2 | 8.0 |
| Barbie | Streaming | HBO Max | 8.5 | 7.0 |
| Everything Everywhere All at Once | Streaming | HBO Max | 9.7 | 8.1 |

You could then query your collection:
- "Show me all movies available on Disney+"
- "Which movies on Amazon Prime Video do I rate highest?"
- "Compare my ratings vs IMDb across all my streaming services"

## A Useful Go Movie Application

A real application could offer **search & filtering** by title, genre, actor, year, and streaming service. You could **manage your collection**—add movies, rate them, mark as watched, create watchlists. It could show **recommendations** based on your ratings and provide **analytics** like your favorite actors and genres.

**Why better than IMDb?**
- Track your personal ratings separately
- See streaming locations automatically
- Own your data (offline, private, no ads)
- Custom features you design yourself
- Full SQL access for any question you want to ask

## GenAI Tools

This project was developed with GitHub Copilot and Claude, which assisted in writing the Python data pipeline, implementing the Go application, and optimizing database queries. AI tools accelerated development of this project.