package database

import (
	"fmt"
	"Spotify/internal/models"
	"gorm.io/gorm"
)


//MigrateAll runs all migrations for the database for every service

func MigrateAll(db *gorm.DB) error{
	fmt.Println("Running migrations for all services...")

	//Authentication Service tables
	err := db.AutoMigrate(
		&models.User{},
	)
	if err != nil {
		return fmt.Errorf("failed to migrate auth tables: %w", err)
	}
	fmt.Println("Authentication Service tables migrated successfully")

	//Music Service tables
	err = db.AutoMigrate(
		&models.Artist{},
		&models.Album{},
		&models.Genre{},
		&models.Song{},
		&models.UserSongLike{},
		&models.PlayHistory{},
	)
	if err != nil {
		return fmt.Errorf("failed to migrate music tables: %w", err)
	}
	fmt.Println("Music Service tables migrated successfully")


	//Playlist Service tables
	err = db.AutoMigrate(
		&models.Playlist{},
		&models.PlaylistSong{},
		&models.PlaylistFollower{},
	)
	if err != nil {
		return fmt.Errorf("failed to migrate playlist tables: %w", err)
	}
	fmt.Println("Playlist Service tables migrated successfully")


	//Chat Service tables
	err = db.AutoMigrate(
		&models.ChatRoom{},
		&models.RoomMember{},
		&models.Message{},
		&models.MessageReaction{},
	)
	if err != nil {
		return fmt.Errorf("failed to migrate chat tables: %w", err)
	}
	fmt.Println("✅ Chat tables migrated")

	// Media Service Tables
	err = db.AutoMigrate(
		&models.UploadedFile{},
		&models.AudioMetadata{},
	)
	if err != nil {
		return fmt.Errorf("failed to migrate media tables: %w", err)
	}
	fmt.Println("✅ Media tables migrated")

	// Social Service Tables
	err = db.AutoMigrate(
		&models.Friendship{},
		&models.UserFollow{},
		&models.ArtistFollow{},
		&models.UserActivity{},
	)
	if err != nil {
		return fmt.Errorf("failed to migrate social tables: %w", err)
	}
	fmt.Println("✅ Social tables migrated")

	//Create indexes for faster lookups
	err = createIndexes(db)
	if err != nil {
		return fmt.Errorf("failed to create indexes: %w", err)
	}
	fmt.Println("✅ Indexes created successfully")


	
	// Insert sample data
	err = insertSampleData(db)
	if err != nil {
		return fmt.Errorf("failed to insert sample data: %w", err)
	}
	fmt.Println("✅ Sample data inserted")

	fmt.Println("🎉 All database migrations completed successfully!")
	return nil
}

// createIndexes creates database indexes for better query performance
func createIndexes(db *gorm.DB) error {
	// Music service indexes
	db.Exec("CREATE INDEX IF NOT EXISTS idx_songs_artist_id ON songs(artist_id)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_songs_album_id ON songs(album_id)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_songs_play_count ON songs(play_count DESC)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_songs_like_count ON songs(like_count DESC)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_songs_created_at ON songs(created_at DESC)")
	
	// User activity indexes
	db.Exec("CREATE INDEX IF NOT EXISTS idx_play_history_user_id ON play_histories(user_id)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_play_history_played_at ON play_histories(played_at DESC)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_user_song_likes_user_id ON user_song_likes(user_id)")
	
	// Playlist indexes
	db.Exec("CREATE INDEX IF NOT EXISTS idx_playlists_user_id ON playlists(user_id)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_playlists_is_public ON playlists(is_public)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_playlist_songs_playlist_id ON playlist_songs(playlist_id)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_playlist_songs_position ON playlist_songs(position)")
	
	// Chat indexes
	db.Exec("CREATE INDEX IF NOT EXISTS idx_messages_room_id ON messages(room_id)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_messages_sent_at ON messages(sent_at DESC)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_room_members_room_id ON room_members(room_id)")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_room_members_user_id ON room_members(user_id)")
	
	// Search indexes for text fields
	db.Exec("CREATE INDEX IF NOT EXISTS idx_songs_title_search ON songs USING gin(to_tsvector('english', title))")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_artists_name_search ON artists USING gin(to_tsvector('english', name))")
	db.Exec("CREATE INDEX IF NOT EXISTS idx_albums_title_search ON albums USING gin(to_tsvector('english', title))")
	
	return nil
}

// insertSampleData inserts sample data for development and testing
func insertSampleData(db *gorm.DB) error {
	// Check if data already exists
	var userCount int64
	db.Model(&models.User{}).Count(&userCount)
	if userCount > 0 {
		fmt.Println("ℹ️  Sample data already exists, skipping...")
		return nil
	}

	// Sample Genres
	genres := []models.Genre{
		{Name: "Pop", Description: "Popular music"},
		{Name: "Rock", Description: "Rock music"},
		{Name: "Hip Hop", Description: "Hip hop and rap music"},
		{Name: "Electronic", Description: "Electronic dance music"},
		{Name: "Jazz", Description: "Jazz music"},
		{Name: "Classical", Description: "Classical music"},
		{Name: "Country", Description: "Country music"},
		{Name: "R&B", Description: "Rhythm and blues"},
		{Name: "Reggae", Description: "Reggae music"},
		{Name: "Folk", Description: "Folk music"},
	}
	
	for _, genre := range genres {
		db.FirstOrCreate(&genre, models.Genre{Name: genre.Name})
	}

	// Sample Artists
	artists := []models.Artist{
		{Name: "The Weeknd", Bio: "Canadian singer and songwriter", Verified: true, FollowCount: 50000000},
		{Name: "Taylor Swift", Bio: "American singer-songwriter", Verified: true, FollowCount: 80000000},
		{Name: "Drake", Bio: "Canadian rapper and singer", Verified: true, FollowCount: 60000000},
		{Name: "Billie Eilish", Bio: "American singer and songwriter", Verified: true, FollowCount: 40000000},
		{Name: "Ed Sheeran", Bio: "English singer-songwriter", Verified: true, FollowCount: 45000000},
		{Name: "Adele", Bio: "English singer-songwriter", Verified: true, FollowCount: 35000000},
		{Name: "Post Malone", Bio: "American rapper and singer", Verified: true, FollowCount: 30000000},
		{Name: "Ariana Grande", Bio: "American singer and actress", Verified: true, FollowCount: 70000000},
	}
	
	for _, artist := range artists {
		db.FirstOrCreate(&artist, models.Artist{Name: artist.Name})
	}

	// Sample Albums
	albums := []models.Album{
		{Title: "After Hours", ArtistID: 1, Description: "Fourth studio album"},
		{Title: "Folklore", ArtistID: 2, Description: "Eighth studio album"},
		{Title: "Certified Lover Boy", ArtistID: 3, Description: "Sixth studio album"},
		{Title: "Happier Than Ever", ArtistID: 4, Description: "Second studio album"},
		{Title: "Divide", ArtistID: 5, Description: "Third studio album"},
	}
	
	for _, album := range albums {
		db.FirstOrCreate(&album, models.Album{Title: album.Title, ArtistID: album.ArtistID})
	}

	// Sample Songs with realistic S3 URLs
	songs := []models.Song{
		{Title: "Blinding Lights", Duration: 200, ArtistID: 1, AlbumID: 1, FileURL: "https://spotify-clone-music.s3.amazonaws.com/audio/sample/blinding-lights.mp3", PlayCount: 2000000, LikeCount: 150000},
		{Title: "The Hills", Duration: 242, ArtistID: 1, FileURL: "https://spotify-clone-music.s3.amazonaws.com/audio/sample/the-hills.mp3", PlayCount: 1500000, LikeCount: 120000},
		{Title: "Cardigan", Duration: 238, ArtistID: 2, AlbumID: 2, FileURL: "https://spotify-clone-music.s3.amazonaws.com/audio/sample/cardigan.mp3", PlayCount: 800000, LikeCount: 90000},
		{Title: "Anti-Hero", Duration: 200, ArtistID: 2, FileURL: "https://spotify-clone-music.s3.amazonaws.com/audio/sample/anti-hero.mp3", PlayCount: 1200000, LikeCount: 110000},
		{Title: "God's Plan", Duration: 198, ArtistID: 3, AlbumID: 3, FileURL: "https://spotify-clone-music.s3.amazonaws.com/audio/sample/gods-plan.mp3", PlayCount: 1800000, LikeCount: 140000},
		{Title: "Bad Guy", Duration: 194, ArtistID: 4, AlbumID: 4, FileURL: "https://spotify-clone-music.s3.amazonaws.com/audio/sample/bad-guy.mp3", PlayCount: 2500000, LikeCount: 180000},
		{Title: "Shape of You", Duration: 233, ArtistID: 5, AlbumID: 5, FileURL: "https://spotify-clone-music.s3.amazonaws.com/audio/sample/shape-of-you.mp3", PlayCount: 3000000, LikeCount: 220000},
		{Title: "Someone Like You", Duration: 285, ArtistID: 6, FileURL: "https://spotify-clone-music.s3.amazonaws.com/audio/sample/someone-like-you.mp3", PlayCount: 1000000, LikeCount: 85000},
		{Title: "Circles", Duration: 215, ArtistID: 7, FileURL: "https://spotify-clone-music.s3.amazonaws.com/audio/sample/circles.mp3", PlayCount: 900000, LikeCount: 75000},
		{Title: "Thank U, Next", Duration: 207, ArtistID: 8, FileURL: "https://spotify-clone-music.s3.amazonaws.com/audio/sample/thank-u-next.mp3", PlayCount: 1100000, LikeCount: 95000},
	}
	
	for _, song := range songs {
		db.FirstOrCreate(&song, models.Song{Title: song.Title, ArtistID: song.ArtistID})
	}

	fmt.Println("🎵 Sample music data created:")
	fmt.Printf("   - %d Genres\n", len(genres))
	fmt.Printf("   - %d Artists\n", len(artists))
	fmt.Printf("   - %d Albums\n", len(albums))
	fmt.Printf("   - %d Songs\n", len(songs))

	return nil
}

//Additional models for 