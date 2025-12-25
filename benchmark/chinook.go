package benchmark

import (
	"fmt"
	"os"

	"github.com/arsheenali/codemode-sqlite-mcp/pkg/tools"
)

// ChinookScenarios returns complex benchmark scenarios using the Chinook database
func GetChinookScenarios() []Scenario {
	return []Scenario{
		// Basic queries
		{
			Name:        "chinook_list_artists",
			Description: "List all artists",
			Task:        "List the first 10 artists in the database alphabetically",
			Complexity:  "simple",
			Category:    "query",
		},
		{
			Name:        "chinook_album_count",
			Description: "Count albums per artist",
			Task:        "How many albums does the artist 'Iron Maiden' have?",
			Complexity:  "medium",
			Category:    "query",
		},

		// Joins
		{
			Name:        "chinook_artist_albums",
			Description: "Artist with albums join",
			Task:        "List all albums by 'Led Zeppelin' with their track counts",
			Complexity:  "complex",
			Category:    "analytics",
		},
		{
			Name:        "chinook_customer_spending",
			Description: "Customer invoice totals",
			Task:        "Find the top 5 customers by total spending, showing their name, country, and total amount spent",
			Complexity:  "complex",
			Category:    "analytics",
		},

		// Aggregations
		{
			Name:        "chinook_genre_stats",
			Description: "Genre statistics",
			Task:        "For each music genre, show the total number of tracks and the average track length in minutes",
			Complexity:  "complex",
			Category:    "analytics",
		},
		{
			Name:        "chinook_sales_by_country",
			Description: "Sales analytics by country",
			Task:        "Show the total sales amount for each country, sorted by revenue descending. Include number of invoices per country.",
			Complexity:  "complex",
			Category:    "analytics",
		},

		// Multi-step operations
		{
			Name:        "chinook_playlist_analysis",
			Description: "Playlist track analysis",
			Task:        "Find the playlist with the most tracks and list its top 5 longest songs with artist names",
			Complexity:  "extreme",
			Category:    "analytics",
		},
		{
			Name:        "chinook_employee_sales",
			Description: "Employee sales performance",
			Task:        "Calculate total sales for each sales support agent (employee), showing their full name and total sales amount",
			Complexity:  "extreme",
			Category:    "analytics",
		},

		// Very complex
		{
			Name:        "chinook_comprehensive_report",
			Description: "Multi-table comprehensive report",
			Task:        "Generate a report showing: 1) Total number of tracks, 2) Total revenue, 3) Most popular genre by track count, 4) Customer with highest spending",
			Complexity:  "extreme",
			Category:    "multi-step",
		},
	}
}

// SetupChinookDatabase creates and populates the Chinook-style database
func SetupChinookDatabase(dbPath string) (*tools.Registry, func(), error) {
	os.Remove(dbPath)

	if err := tools.InitDB(dbPath); err != nil {
		return nil, nil, fmt.Errorf("failed to init db: %w", err)
	}

	registry := tools.NewRegistry()

	// Create Chinook schema
	schema := []string{
		// Artists
		`CREATE TABLE artists (
			ArtistId INTEGER PRIMARY KEY AUTOINCREMENT,
			Name TEXT NOT NULL
		)`,
		// Albums
		`CREATE TABLE albums (
			AlbumId INTEGER PRIMARY KEY AUTOINCREMENT,
			Title TEXT NOT NULL,
			ArtistId INTEGER NOT NULL,
			FOREIGN KEY (ArtistId) REFERENCES artists(ArtistId)
		)`,
		// Genres
		`CREATE TABLE genres (
			GenreId INTEGER PRIMARY KEY AUTOINCREMENT,
			Name TEXT NOT NULL
		)`,
		// MediaTypes
		`CREATE TABLE media_types (
			MediaTypeId INTEGER PRIMARY KEY AUTOINCREMENT,
			Name TEXT
		)`,
		// Tracks
		`CREATE TABLE tracks (
			TrackId INTEGER PRIMARY KEY AUTOINCREMENT,
			Name TEXT NOT NULL,
			AlbumId INTEGER,
			MediaTypeId INTEGER NOT NULL,
			GenreId INTEGER,
			Composer TEXT,
			Milliseconds INTEGER NOT NULL,
			Bytes INTEGER,
			UnitPrice REAL NOT NULL,
			FOREIGN KEY (AlbumId) REFERENCES albums(AlbumId),
			FOREIGN KEY (GenreId) REFERENCES genres(GenreId),
			FOREIGN KEY (MediaTypeId) REFERENCES media_types(MediaTypeId)
		)`,
		// Playlists
		`CREATE TABLE playlists (
			PlaylistId INTEGER PRIMARY KEY AUTOINCREMENT,
			Name TEXT
		)`,
		// Playlist Tracks (junction table)
		`CREATE TABLE playlist_track (
			PlaylistId INTEGER NOT NULL,
			TrackId INTEGER NOT NULL,
			PRIMARY KEY (PlaylistId, TrackId),
			FOREIGN KEY (PlaylistId) REFERENCES playlists(PlaylistId),
			FOREIGN KEY (TrackId) REFERENCES tracks(TrackId)
		)`,
		// Employees
		`CREATE TABLE employees (
			EmployeeId INTEGER PRIMARY KEY AUTOINCREMENT,
			LastName TEXT NOT NULL,
			FirstName TEXT NOT NULL,
			Title TEXT,
			ReportsTo INTEGER,
			BirthDate TEXT,
			HireDate TEXT,
			Address TEXT,
			City TEXT,
			State TEXT,
			Country TEXT,
			PostalCode TEXT,
			Phone TEXT,
			Email TEXT,
			FOREIGN KEY (ReportsTo) REFERENCES employees(EmployeeId)
		)`,
		// Customers
		`CREATE TABLE customers (
			CustomerId INTEGER PRIMARY KEY AUTOINCREMENT,
			FirstName TEXT NOT NULL,
			LastName TEXT NOT NULL,
			Company TEXT,
			Address TEXT,
			City TEXT,
			State TEXT,
			Country TEXT,
			PostalCode TEXT,
			Phone TEXT,
			Email TEXT NOT NULL,
			SupportRepId INTEGER,
			FOREIGN KEY (SupportRepId) REFERENCES employees(EmployeeId)
		)`,
		// Invoices
		`CREATE TABLE invoices (
			InvoiceId INTEGER PRIMARY KEY AUTOINCREMENT,
			CustomerId INTEGER NOT NULL,
			InvoiceDate TEXT NOT NULL,
			BillingAddress TEXT,
			BillingCity TEXT,
			BillingState TEXT,
			BillingCountry TEXT,
			BillingPostalCode TEXT,
			Total REAL NOT NULL,
			FOREIGN KEY (CustomerId) REFERENCES customers(CustomerId)
		)`,
		// Invoice Items
		`CREATE TABLE invoice_items (
			InvoiceLineId INTEGER PRIMARY KEY AUTOINCREMENT,
			InvoiceId INTEGER NOT NULL,
			TrackId INTEGER NOT NULL,
			UnitPrice REAL NOT NULL,
			Quantity INTEGER NOT NULL,
			FOREIGN KEY (InvoiceId) REFERENCES invoices(InvoiceId),
			FOREIGN KEY (TrackId) REFERENCES tracks(TrackId)
		)`,
	}

	for _, sql := range schema {
		if _, err := registry.Call("query", map[string]interface{}{"sql": sql}); err != nil {
			return nil, nil, fmt.Errorf("failed to create schema: %w", err)
		}
	}

	// Insert sample data
	if err := insertChinookData(registry); err != nil {
		return nil, nil, fmt.Errorf("failed to insert data: %w", err)
	}

	cleanup := func() {
		tools.CloseDB()
		os.Remove(dbPath)
	}

	return registry, cleanup, nil
}

func insertChinookData(registry *tools.Registry) error {
	// Artists
	artists := []string{
		"AC/DC", "Accept", "Aerosmith", "Alanis Morissette", "Alice In Chains",
		"Iron Maiden", "Led Zeppelin", "Metallica", "Nirvana", "Pearl Jam",
		"Pink Floyd", "Queen", "Red Hot Chili Peppers", "The Beatles", "U2",
	}
	for _, name := range artists {
		registry.Call("create_record", map[string]interface{}{
			"table": "artists",
			"data":  map[string]interface{}{"Name": name},
		})
	}

	// Albums (multiple per artist)
	albums := []map[string]interface{}{
		{"Title": "For Those About To Rock", "ArtistId": float64(1)},
		{"Title": "Let There Be Rock", "ArtistId": float64(1)},
		{"Title": "Balls to the Wall", "ArtistId": float64(2)},
		{"Title": "Big Ones", "ArtistId": float64(3)},
		{"Title": "Jagged Little Pill", "ArtistId": float64(4)},
		{"Title": "Facelift", "ArtistId": float64(5)},
		{"Title": "The Number of the Beast", "ArtistId": float64(6)},
		{"Title": "Piece of Mind", "ArtistId": float64(6)},
		{"Title": "Powerslave", "ArtistId": float64(6)},
		{"Title": "Led Zeppelin I", "ArtistId": float64(7)},
		{"Title": "Led Zeppelin II", "ArtistId": float64(7)},
		{"Title": "Led Zeppelin IV", "ArtistId": float64(7)},
		{"Title": "Houses of the Holy", "ArtistId": float64(7)},
		{"Title": "Master of Puppets", "ArtistId": float64(8)},
		{"Title": "Ride the Lightning", "ArtistId": float64(8)},
		{"Title": "Nevermind", "ArtistId": float64(9)},
		{"Title": "Ten", "ArtistId": float64(10)},
		{"Title": "The Dark Side of the Moon", "ArtistId": float64(11)},
		{"Title": "A Night at the Opera", "ArtistId": float64(12)},
		{"Title": "Blood Sugar Sex Magik", "ArtistId": float64(13)},
		{"Title": "Abbey Road", "ArtistId": float64(14)},
		{"Title": "The Joshua Tree", "ArtistId": float64(15)},
	}
	for _, album := range albums {
		registry.Call("create_record", map[string]interface{}{
			"table": "albums",
			"data":  album,
		})
	}

	// Genres
	genres := []string{"Rock", "Metal", "Alternative", "Pop", "Jazz", "Blues", "Classical", "Electronic"}
	for _, name := range genres {
		registry.Call("create_record", map[string]interface{}{
			"table": "genres",
			"data":  map[string]interface{}{"Name": name},
		})
	}

	// Media Types
	registry.Call("create_record", map[string]interface{}{
		"table": "media_types",
		"data":  map[string]interface{}{"Name": "MPEG audio file"},
	})
	registry.Call("create_record", map[string]interface{}{
		"table": "media_types",
		"data":  map[string]interface{}{"Name": "AAC audio file"},
	})

	// Tracks (sample tracks for each album)
	tracks := []map[string]interface{}{
		{"Name": "For Those About To Rock", "AlbumId": float64(1), "MediaTypeId": float64(1), "GenreId": float64(1), "Milliseconds": float64(343719), "UnitPrice": float64(0.99)},
		{"Name": "Put The Finger On You", "AlbumId": float64(1), "MediaTypeId": float64(1), "GenreId": float64(1), "Milliseconds": float64(205662), "UnitPrice": float64(0.99)},
		{"Name": "Let There Be Rock", "AlbumId": float64(2), "MediaTypeId": float64(1), "GenreId": float64(1), "Milliseconds": float64(366654), "UnitPrice": float64(0.99)},
		{"Name": "Run to the Hills", "AlbumId": float64(7), "MediaTypeId": float64(1), "GenreId": float64(2), "Milliseconds": float64(228340), "UnitPrice": float64(0.99)},
		{"Name": "The Number of the Beast", "AlbumId": float64(7), "MediaTypeId": float64(1), "GenreId": float64(2), "Milliseconds": float64(293407), "UnitPrice": float64(0.99)},
		{"Name": "Hallowed Be Thy Name", "AlbumId": float64(7), "MediaTypeId": float64(1), "GenreId": float64(2), "Milliseconds": float64(428669), "UnitPrice": float64(0.99)},
		{"Name": "The Trooper", "AlbumId": float64(8), "MediaTypeId": float64(1), "GenreId": float64(2), "Milliseconds": float64(251454), "UnitPrice": float64(0.99)},
		{"Name": "Good Times Bad Times", "AlbumId": float64(10), "MediaTypeId": float64(1), "GenreId": float64(1), "Milliseconds": float64(166221), "UnitPrice": float64(0.99)},
		{"Name": "Whole Lotta Love", "AlbumId": float64(11), "MediaTypeId": float64(1), "GenreId": float64(1), "Milliseconds": float64(334471), "UnitPrice": float64(0.99)},
		{"Name": "Stairway to Heaven", "AlbumId": float64(12), "MediaTypeId": float64(1), "GenreId": float64(1), "Milliseconds": float64(482830), "UnitPrice": float64(0.99)},
		{"Name": "Black Dog", "AlbumId": float64(12), "MediaTypeId": float64(1), "GenreId": float64(1), "Milliseconds": float64(296672), "UnitPrice": float64(0.99)},
		{"Name": "Rock and Roll", "AlbumId": float64(12), "MediaTypeId": float64(1), "GenreId": float64(1), "Milliseconds": float64(220917), "UnitPrice": float64(0.99)},
		{"Name": "The Rain Song", "AlbumId": float64(13), "MediaTypeId": float64(1), "GenreId": float64(1), "Milliseconds": float64(459180), "UnitPrice": float64(0.99)},
		{"Name": "Master of Puppets", "AlbumId": float64(14), "MediaTypeId": float64(1), "GenreId": float64(2), "Milliseconds": float64(515239), "UnitPrice": float64(0.99)},
		{"Name": "Battery", "AlbumId": float64(14), "MediaTypeId": float64(1), "GenreId": float64(2), "Milliseconds": float64(312424), "UnitPrice": float64(0.99)},
		{"Name": "Smells Like Teen Spirit", "AlbumId": float64(16), "MediaTypeId": float64(1), "GenreId": float64(3), "Milliseconds": float64(301296), "UnitPrice": float64(0.99)},
		{"Name": "Come As You Are", "AlbumId": float64(16), "MediaTypeId": float64(1), "GenreId": float64(3), "Milliseconds": float64(219219), "UnitPrice": float64(0.99)},
		{"Name": "Money", "AlbumId": float64(18), "MediaTypeId": float64(1), "GenreId": float64(1), "Milliseconds": float64(382830), "UnitPrice": float64(0.99)},
		{"Name": "Time", "AlbumId": float64(18), "MediaTypeId": float64(1), "GenreId": float64(1), "Milliseconds": float64(413880), "UnitPrice": float64(0.99)},
		{"Name": "Bohemian Rhapsody", "AlbumId": float64(19), "MediaTypeId": float64(1), "GenreId": float64(1), "Milliseconds": float64(354320), "UnitPrice": float64(0.99)},
		{"Name": "Under the Bridge", "AlbumId": float64(20), "MediaTypeId": float64(1), "GenreId": float64(3), "Milliseconds": float64(264359), "UnitPrice": float64(0.99)},
		{"Name": "Come Together", "AlbumId": float64(21), "MediaTypeId": float64(1), "GenreId": float64(1), "Milliseconds": float64(259947), "UnitPrice": float64(0.99)},
		{"Name": "With or Without You", "AlbumId": float64(22), "MediaTypeId": float64(1), "GenreId": float64(1), "Milliseconds": float64(296840), "UnitPrice": float64(0.99)},
	}
	for _, track := range tracks {
		registry.Call("create_record", map[string]interface{}{
			"table": "tracks",
			"data":  track,
		})
	}

	// Playlists
	playlists := []string{"Classic Rock", "Heavy Metal", "90s Hits", "Road Trip", "Workout Mix"}
	for _, name := range playlists {
		registry.Call("create_record", map[string]interface{}{
			"table": "playlists",
			"data":  map[string]interface{}{"Name": name},
		})
	}

	// Playlist Tracks
	playlistTracks := []map[string]interface{}{
		{"PlaylistId": float64(1), "TrackId": float64(1)},
		{"PlaylistId": float64(1), "TrackId": float64(3)},
		{"PlaylistId": float64(1), "TrackId": float64(8)},
		{"PlaylistId": float64(1), "TrackId": float64(9)},
		{"PlaylistId": float64(1), "TrackId": float64(10)},
		{"PlaylistId": float64(1), "TrackId": float64(11)},
		{"PlaylistId": float64(1), "TrackId": float64(18)},
		{"PlaylistId": float64(1), "TrackId": float64(19)},
		{"PlaylistId": float64(1), "TrackId": float64(20)},
		{"PlaylistId": float64(2), "TrackId": float64(4)},
		{"PlaylistId": float64(2), "TrackId": float64(5)},
		{"PlaylistId": float64(2), "TrackId": float64(6)},
		{"PlaylistId": float64(2), "TrackId": float64(7)},
		{"PlaylistId": float64(2), "TrackId": float64(14)},
		{"PlaylistId": float64(2), "TrackId": float64(15)},
		{"PlaylistId": float64(3), "TrackId": float64(16)},
		{"PlaylistId": float64(3), "TrackId": float64(17)},
		{"PlaylistId": float64(3), "TrackId": float64(21)},
		{"PlaylistId": float64(4), "TrackId": float64(10)},
		{"PlaylistId": float64(4), "TrackId": float64(20)},
		{"PlaylistId": float64(4), "TrackId": float64(22)},
		{"PlaylistId": float64(4), "TrackId": float64(23)},
	}
	for _, pt := range playlistTracks {
		registry.Call("query", map[string]interface{}{
			"sql": fmt.Sprintf("INSERT INTO playlist_track (PlaylistId, TrackId) VALUES (%v, %v)",
				pt["PlaylistId"], pt["TrackId"]),
		})
	}

	// Employees
	employees := []map[string]interface{}{
		{"FirstName": "Andrew", "LastName": "Adams", "Title": "General Manager", "Email": "andrew@chinook.com"},
		{"FirstName": "Nancy", "LastName": "Edwards", "Title": "Sales Manager", "ReportsTo": float64(1), "Email": "nancy@chinook.com"},
		{"FirstName": "Jane", "LastName": "Peacock", "Title": "Sales Support Agent", "ReportsTo": float64(2), "Email": "jane@chinook.com"},
		{"FirstName": "Margaret", "LastName": "Park", "Title": "Sales Support Agent", "ReportsTo": float64(2), "Email": "margaret@chinook.com"},
		{"FirstName": "Steve", "LastName": "Johnson", "Title": "Sales Support Agent", "ReportsTo": float64(2), "Email": "steve@chinook.com"},
	}
	for _, emp := range employees {
		registry.Call("create_record", map[string]interface{}{
			"table": "employees",
			"data":  emp,
		})
	}

	// Customers
	customers := []map[string]interface{}{
		{"FirstName": "Luis", "LastName": "Goncalves", "Country": "Brazil", "Email": "luis@email.com", "SupportRepId": float64(3)},
		{"FirstName": "Leonie", "LastName": "Kohler", "Country": "Germany", "Email": "leonie@email.com", "SupportRepId": float64(4)},
		{"FirstName": "Francois", "LastName": "Tremblay", "Country": "Canada", "Email": "francois@email.com", "SupportRepId": float64(3)},
		{"FirstName": "Bjorn", "LastName": "Hansen", "Country": "Norway", "Email": "bjorn@email.com", "SupportRepId": float64(5)},
		{"FirstName": "Helena", "LastName": "Holy", "Country": "Czech Republic", "Email": "helena@email.com", "SupportRepId": float64(4)},
		{"FirstName": "Mark", "LastName": "Philips", "Country": "Canada", "Email": "mark@email.com", "SupportRepId": float64(5)},
		{"FirstName": "Tim", "LastName": "Goyer", "Country": "USA", "Email": "tim@email.com", "SupportRepId": float64(3)},
		{"FirstName": "Daan", "LastName": "Peeters", "Country": "Belgium", "Email": "daan@email.com", "SupportRepId": float64(4)},
		{"FirstName": "Kara", "LastName": "Nielsen", "Country": "Denmark", "Email": "kara@email.com", "SupportRepId": float64(5)},
		{"FirstName": "Eduardo", "LastName": "Martins", "Country": "Brazil", "Email": "eduardo@email.com", "SupportRepId": float64(3)},
	}
	for _, cust := range customers {
		registry.Call("create_record", map[string]interface{}{
			"table": "customers",
			"data":  cust,
		})
	}

	// Invoices
	invoices := []map[string]interface{}{
		{"CustomerId": float64(1), "InvoiceDate": "2023-01-01", "BillingCountry": "Brazil", "Total": float64(15.84)},
		{"CustomerId": float64(1), "InvoiceDate": "2023-04-15", "BillingCountry": "Brazil", "Total": float64(8.91)},
		{"CustomerId": float64(2), "InvoiceDate": "2023-02-10", "BillingCountry": "Germany", "Total": float64(12.87)},
		{"CustomerId": float64(3), "InvoiceDate": "2023-01-20", "BillingCountry": "Canada", "Total": float64(5.94)},
		{"CustomerId": float64(4), "InvoiceDate": "2023-03-05", "BillingCountry": "Norway", "Total": float64(9.90)},
		{"CustomerId": float64(5), "InvoiceDate": "2023-02-28", "BillingCountry": "Czech Republic", "Total": float64(7.92)},
		{"CustomerId": float64(6), "InvoiceDate": "2023-04-01", "BillingCountry": "Canada", "Total": float64(21.78)},
		{"CustomerId": float64(7), "InvoiceDate": "2023-01-15", "BillingCountry": "USA", "Total": float64(18.81)},
		{"CustomerId": float64(7), "InvoiceDate": "2023-05-10", "BillingCountry": "USA", "Total": float64(11.88)},
		{"CustomerId": float64(8), "InvoiceDate": "2023-03-20", "BillingCountry": "Belgium", "Total": float64(4.95)},
		{"CustomerId": float64(9), "InvoiceDate": "2023-04-25", "BillingCountry": "Denmark", "Total": float64(6.93)},
		{"CustomerId": float64(10), "InvoiceDate": "2023-02-05", "BillingCountry": "Brazil", "Total": float64(13.86)},
	}
	for _, inv := range invoices {
		registry.Call("create_record", map[string]interface{}{
			"table": "invoices",
			"data":  inv,
		})
	}

	// Invoice Items
	invoiceItems := []map[string]interface{}{
		{"InvoiceId": float64(1), "TrackId": float64(1), "UnitPrice": float64(0.99), "Quantity": float64(2)},
		{"InvoiceId": float64(1), "TrackId": float64(2), "UnitPrice": float64(0.99), "Quantity": float64(1)},
		{"InvoiceId": float64(1), "TrackId": float64(3), "UnitPrice": float64(0.99), "Quantity": float64(3)},
		{"InvoiceId": float64(2), "TrackId": float64(4), "UnitPrice": float64(0.99), "Quantity": float64(2)},
		{"InvoiceId": float64(2), "TrackId": float64(5), "UnitPrice": float64(0.99), "Quantity": float64(1)},
		{"InvoiceId": float64(3), "TrackId": float64(10), "UnitPrice": float64(0.99), "Quantity": float64(3)},
		{"InvoiceId": float64(3), "TrackId": float64(11), "UnitPrice": float64(0.99), "Quantity": float64(2)},
		{"InvoiceId": float64(4), "TrackId": float64(16), "UnitPrice": float64(0.99), "Quantity": float64(2)},
		{"InvoiceId": float64(5), "TrackId": float64(20), "UnitPrice": float64(0.99), "Quantity": float64(3)},
		{"InvoiceId": float64(6), "TrackId": float64(14), "UnitPrice": float64(0.99), "Quantity": float64(2)},
		{"InvoiceId": float64(7), "TrackId": float64(9), "UnitPrice": float64(0.99), "Quantity": float64(4)},
		{"InvoiceId": float64(7), "TrackId": float64(10), "UnitPrice": float64(0.99), "Quantity": float64(5)},
		{"InvoiceId": float64(8), "TrackId": float64(18), "UnitPrice": float64(0.99), "Quantity": float64(3)},
		{"InvoiceId": float64(8), "TrackId": float64(19), "UnitPrice": float64(0.99), "Quantity": float64(4)},
		{"InvoiceId": float64(9), "TrackId": float64(22), "UnitPrice": float64(0.99), "Quantity": float64(2)},
		{"InvoiceId": float64(10), "TrackId": float64(23), "UnitPrice": float64(0.99), "Quantity": float64(1)},
		{"InvoiceId": float64(11), "TrackId": float64(6), "UnitPrice": float64(0.99), "Quantity": float64(2)},
		{"InvoiceId": float64(12), "TrackId": float64(7), "UnitPrice": float64(0.99), "Quantity": float64(3)},
		{"InvoiceId": float64(12), "TrackId": float64(8), "UnitPrice": float64(0.99), "Quantity": float64(2)},
	}
	for _, item := range invoiceItems {
		registry.Call("create_record", map[string]interface{}{
			"table": "invoice_items",
			"data":  item,
		})
	}

	return nil
}
