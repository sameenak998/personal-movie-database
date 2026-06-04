"""
Setup script to create and populate a DuckDB movie database from CSV files.

This script:
1. Reads four CSV files (movies, genres, actors, roles)
2. Creates Polars DataFrames with appropriate schemas
3. Stores them as tables in a DuckDB database
"""

import polars as pl
import duckdb
import os

# Define the directory containing the CSV files
DATA_DIR = os.path.dirname(os.path.abspath(__file__))
DB_PATH = os.path.join(DATA_DIR, "movie_database.db")


def create_database():
    """Create and populate the DuckDB movie database."""
    
    # Define schema for each table
    movies_schema = {
        "movie_id": pl.Int32,
        "name": pl.Utf8,
        "year": pl.Int32,
        "rank": pl.Float32,
    }
    
    genres_schema = {
        "movie_id": pl.Int32,
        "genre": pl.Utf8,
    }
    
    actors_schema = {
        "actor_id": pl.Int32,
        "first_name": pl.Utf8,
        "last_name": pl.Utf8,
        "gender": pl.Utf8,
    }
    
    roles_schema = {
        "actor_id": pl.Int32,
        "movie_id": pl.Int32,
        "role": pl.Utf8,
    }
    
    print("Reading CSV files...")
    
    # Read CSV files into Polars DataFrames with specified schemas
    movies_df = pl.read_csv(
        os.path.join(DATA_DIR, "aan520_w5a_movies2000After.csv"),
        schema=movies_schema
    )
    
    genres_df = pl.read_csv(
        os.path.join(DATA_DIR, "aan520_w5a_genres2000After.csv"),
        schema=genres_schema
    )
    
    actors_df = pl.read_csv(
        os.path.join(DATA_DIR, "aan520_w5a_actors2000After.csv"),
        schema=actors_schema
    )
    
    roles_df = pl.read_csv(
        os.path.join(DATA_DIR, "aan520_w5a_roles2000After.csv"),
        schema=roles_schema
    )
    
    print(f"Movies: {len(movies_df)} rows")
    print(f"Genres: {len(genres_df)} rows")
    print(f"Actors: {len(actors_df)} rows")
    print(f"Roles: {len(roles_df)} rows")
    
    # Connect to DuckDB database (creates if doesn't exist)
    print(f"\nCreating DuckDB database at {DB_PATH}...")
    conn = duckdb.connect(DB_PATH)
    
    # Create tables from Polars DataFrames (convert to pandas for DuckDB)
    print("Creating tables...")
    # Convert Polars DataFrames to pandas for DuckDB compatibility
    conn.from_df(movies_df.to_pandas()).create("movies")
    conn.from_df(genres_df.to_pandas()).create("genres")
    conn.from_df(actors_df.to_pandas()).create("actors")
    conn.from_df(roles_df.to_pandas()).create("roles")
    
    # Create additional constraints and indexes for better query performance
    print("Creating indexes...")
    
    # Create indexes
    conn.execute("CREATE INDEX idx_genres_movie_id ON genres(movie_id)")
    conn.execute("CREATE INDEX idx_roles_actor_id ON roles(actor_id)")
    conn.execute("CREATE INDEX idx_roles_movie_id ON roles(movie_id)")
    conn.execute("CREATE INDEX idx_movies_year ON movies(year)")
    conn.execute("CREATE INDEX idx_movies_rank ON movies(rank)")
    
    # Display schema information
    print("\n--- Schema Information ---")
    tables = ["movies", "genres", "actors", "roles"]
    for table in tables:
        print(f"\nTable: {table}")
        result = conn.execute(f"DESCRIBE {table}").fetchall()
        for row in result:
            print(f"  {row[0]}: {row[1]}")
    
    # Show some statistics
    print("\n--- Database Statistics ---")
    
    result = conn.execute("""
        SELECT 
            COUNT(DISTINCT movie_id) as unique_movies,
            MIN(year) as earliest_year,
            MAX(year) as latest_year,
            AVG(rank) as avg_rating
        FROM movies
    """).fetchall()
    print(f"Movies: {result[0][0]} unique movies")
    print(f"Year range: {result[0][1]} - {result[0][2]}")
    print(f"Average rating: {result[0][3]:.2f}")
    
    result = conn.execute("""
        SELECT COUNT(DISTINCT actor_id) FROM actors
    """).fetchall()
    print(f"Actors: {result[0][0]} unique actors")
    
    result = conn.execute("""
        SELECT COUNT(DISTINCT genre) FROM genres
    """).fetchall()
    print(f"Genres: {result[0][0]} unique genres")
    
    # Sample query: Top-rated genres
    print("\n--- Sample Query: Top Genres by Average Rating ---")
    result = conn.execute("""
        SELECT 
            g.genre,
            COUNT(DISTINCT g.movie_id) as movie_count,
            ROUND(AVG(m.rank), 2) as avg_rating
        FROM genres g
        JOIN movies m ON g.movie_id = m.movie_id
        GROUP BY g.genre
        ORDER BY avg_rating DESC
        LIMIT 10
    """).fetchall()
    
    print(f"{'Genre':<20} {'Count':<10} {'Avg Rating':<12}")
    print("-" * 42)
    for row in result:
        print(f"{row[0]:<20} {row[1]:<10} {row[2]:<12}")
    
    conn.close()
    print("\nDatabase setup complete!")


if __name__ == "__main__":
    create_database()
