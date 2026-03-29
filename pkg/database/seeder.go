package database

import (
	"log"
	"time"

	"test-ayo/internal/domain/entities"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// Seed runs all seeders. Each seeder is idempotent — it only inserts data when
// the target table is empty, so it is safe to call on every app start.
func Seed(db *gorm.DB) error {
	if err := seedUser(db); err != nil {
		return err
	}
	if err := seedTeamsPlayersMatches(db); err != nil {
		return err
	}
	return nil
}

func seedUser(db *gorm.DB) error {
	var count int64
	db.Model(&entities.User{}).Count(&count)
	if count > 0 {
		return nil
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	user := &entities.User{
		Name:         "Admin XYZ",
		Email:        "admin@xyz.com",
		PasswordHash: string(hashed),
	}
	if err := db.Create(user).Error; err != nil {
		return err
	}

	log.Println("[seeder] admin user created → email: admin@xyz.com | password: password123")
	return nil
}

func seedTeamsPlayersMatches(db *gorm.DB) error {
	var count int64
	db.Model(&entities.Team{}).Count(&count)
	if count > 0 {
		return nil
	}

	return db.Transaction(func(tx *gorm.DB) error {
		return seedTeamsPlayersMatchesTx(tx)
	})
}

func seedTeamsPlayersMatchesTx(db *gorm.DB) error {
	// ─── Teams ────────────────────────────────────────────────────────────────
	teams := []*entities.Team{
		{Name: "Garuda FC", YearFounded: 2010, Address: "Jl. Merdeka No. 1", City: "Jakarta"},
		{Name: "Nusantara United", YearFounded: 2012, Address: "Jl. Setiabudhi No. 5", City: "Bandung"},
		{Name: "Persija Muda", YearFounded: 2015, Address: "Jl. Sudirman No. 10", City: "Jakarta"},
		{Name: "Elang Jawa FC", YearFounded: 2008, Address: "Jl. Ahmad Yani No. 3", City: "Surabaya"},
		{Name: "Sriwijaya Warriors", YearFounded: 2011, Address: "Jl. Demang Lebar Daun No. 7", City: "Palembang"},
		{Name: "Borneo Putra", YearFounded: 2014, Address: "Jl. A. Yani Km 4 No. 9", City: "Balikpapan"},
		{Name: "Makassar United", YearFounded: 2009, Address: "Jl. Perintis Kemerdekaan No. 11", City: "Makassar"},
		{Name: "Bali Island FC", YearFounded: 2016, Address: "Jl. Bypass Ngurah Rai No. 20", City: "Denpasar"},
	}
	if err := db.Create(&teams).Error; err != nil {
		return err
	}
	log.Printf("[seeder] %d teams created", len(teams))

	// ─── Players ──────────────────────────────────────────────────────────────
	type pd struct {
		name         string
		height       float64
		weight       float64
		position     string
		jerseyNumber int
	}

	// 11 players per team: 1 GK, 3 DEF, 3 MID, 4 FWD (varied positions)
	defs := [][]pd{
		// 0: Garuda FC
		{
			{"Wahyu Prasetyo", 182.0, 78.0, entities.PositionGoalkeeper, 1},
			{"Dian Kurniawan", 178.0, 74.0, entities.PositionDefender, 2},
			{"Rizky Fauzan", 176.0, 72.0, entities.PositionDefender, 5},
			{"Teguh Hidayat", 179.0, 76.0, entities.PositionDefender, 3},
			{"Hendro Saputra", 174.0, 70.0, entities.PositionMidfielder, 8},
			{"Arif Wijaya", 177.0, 71.0, entities.PositionMidfielder, 10},
			{"Fandi Pratama", 173.0, 69.0, entities.PositionMidfielder, 6},
			{"Budi Santoso", 175.0, 68.0, entities.PositionStriker, 9},
			{"Agus Setiawan", 176.0, 70.0, entities.PositionStriker, 11},
			{"Riko Alamsyah", 174.0, 67.0, entities.PositionStriker, 7},
			{"Iman Nugraha", 177.0, 72.0, entities.PositionStriker, 14},
		},
		// 1: Nusantara United
		{
			{"Rendi Permana", 183.0, 79.0, entities.PositionGoalkeeper, 1},
			{"Soni Hidayat", 179.0, 75.0, entities.PositionDefender, 3},
			{"Fadli Nugraha", 175.0, 71.0, entities.PositionDefender, 6},
			{"Bagus Santosa", 178.0, 74.0, entities.PositionDefender, 4},
			{"Andi Wijaya", 172.0, 69.0, entities.PositionMidfielder, 7},
			{"Yusuf Hakim", 176.0, 72.0, entities.PositionMidfielder, 10},
			{"Dimas Prasetya", 174.0, 70.0, entities.PositionMidfielder, 8},
			{"Rahmad Santoso", 177.0, 73.0, entities.PositionStriker, 11},
			{"Gilang Permadi", 175.0, 70.0, entities.PositionStriker, 9},
			{"Taufik Rahman", 174.0, 68.0, entities.PositionStriker, 13},
			{"Haris Saputra", 176.0, 71.0, entities.PositionStriker, 17},
		},
		// 2: Persija Muda
		{
			{"Galih Purnomo", 181.0, 77.0, entities.PositionGoalkeeper, 1},
			{"Kevin Susilo", 178.0, 73.0, entities.PositionDefender, 4},
			{"Tono Wibowo", 176.0, 71.0, entities.PositionDefender, 5},
			{"Irfan Maulana", 179.0, 75.0, entities.PositionDefender, 2},
			{"Bagas Pratama", 173.0, 70.0, entities.PositionMidfielder, 8},
			{"Yoga Nugraha", 175.0, 70.0, entities.PositionMidfielder, 6},
			{"Wawan Setyawan", 172.0, 68.0, entities.PositionMidfielder, 7},
			{"Eko Prasetya", 174.0, 68.0, entities.PositionStriker, 9},
			{"Denny Kurniawan", 176.0, 71.0, entities.PositionStriker, 10},
			{"Fajar Ramadhan", 173.0, 67.0, entities.PositionStriker, 11},
			{"Novan Adi", 175.0, 69.0, entities.PositionStriker, 18},
		},
		// 3: Elang Jawa FC
		{
			{"Lutfi Ramadhan", 184.0, 80.0, entities.PositionGoalkeeper, 1},
			{"Hendra Kusuma", 177.0, 73.0, entities.PositionDefender, 2},
			{"Roni Setiawan", 175.0, 70.0, entities.PositionDefender, 4},
			{"Andri Prasetya", 178.0, 74.0, entities.PositionDefender, 3},
			{"Satria Alam", 172.0, 68.0, entities.PositionMidfielder, 7},
			{"Ical Makmur", 173.0, 69.0, entities.PositionMidfielder, 8},
			{"Yayan Suryana", 174.0, 70.0, entities.PositionMidfielder, 6},
			{"Doni Firmansyah", 176.0, 72.0, entities.PositionStriker, 10},
			{"Anang Wijaya", 175.0, 69.0, entities.PositionStriker, 9},
			{"Rian Setiabudi", 177.0, 73.0, entities.PositionStriker, 11},
			{"Geri Alfiano", 174.0, 68.0, entities.PositionStriker, 14},
		},
		// 4: Sriwijaya Warriors
		{
			{"Aldo Pratama", 180.0, 76.0, entities.PositionGoalkeeper, 1},
			{"Suryanto Putra", 177.0, 73.0, entities.PositionDefender, 3},
			{"Reza Pahlevi", 176.0, 72.0, entities.PositionDefender, 5},
			{"Wahid Kurniawan", 178.0, 74.0, entities.PositionDefender, 2},
			{"Iskandar Zulkarnain", 173.0, 69.0, entities.PositionMidfielder, 8},
			{"Yogi Hermawan", 174.0, 70.0, entities.PositionMidfielder, 6},
			{"Dedi Suherman", 172.0, 68.0, entities.PositionMidfielder, 7},
			{"Aprianto Hakim", 175.0, 71.0, entities.PositionStriker, 9},
			{"Heru Laksono", 176.0, 70.0, entities.PositionStriker, 10},
			{"Sigit Purnama", 174.0, 67.0, entities.PositionStriker, 11},
			{"Andika Pratama", 177.0, 72.0, entities.PositionStriker, 13},
		},
		// 5: Borneo Putra
		{
			{"Mahyudi Saleh", 181.0, 78.0, entities.PositionGoalkeeper, 1},
			{"Fikri Abdurrahman", 178.0, 74.0, entities.PositionDefender, 2},
			{"Handi Nugroho", 176.0, 72.0, entities.PositionDefender, 4},
			{"Zainal Abidin", 179.0, 75.0, entities.PositionDefender, 3},
			{"Miftahul Huda", 173.0, 69.0, entities.PositionMidfielder, 6},
			{"Syahril Ramadhan", 175.0, 71.0, entities.PositionMidfielder, 8},
			{"Khairul Anwar", 172.0, 68.0, entities.PositionMidfielder, 7},
			{"Fachrul Razi", 174.0, 69.0, entities.PositionStriker, 9},
			{"Nasrul Badri", 176.0, 72.0, entities.PositionStriker, 10},
			{"Ikhsan Muzakki", 175.0, 70.0, entities.PositionStriker, 11},
			{"Rivaldo Hakim", 177.0, 73.0, entities.PositionStriker, 17},
		},
		// 6: Makassar United
		{
			{"Ibrahim Saad", 182.0, 79.0, entities.PositionGoalkeeper, 1},
			{"Hasrul Amiruddin", 179.0, 75.0, entities.PositionDefender, 3},
			{"Takdir Mansyur", 177.0, 73.0, entities.PositionDefender, 5},
			{"Ruslan Daeng", 178.0, 74.0, entities.PositionDefender, 2},
			{"Amirullah Natsir", 174.0, 70.0, entities.PositionMidfielder, 7},
			{"Faisal Hamid", 173.0, 69.0, entities.PositionMidfielder, 8},
			{"Syukri Mustafa", 172.0, 68.0, entities.PositionMidfielder, 6},
			{"Zulkifli Tahir", 175.0, 71.0, entities.PositionStriker, 9},
			{"Ridwan Palallo", 176.0, 72.0, entities.PositionStriker, 10},
			{"Mukhlis Daeng Gassing", 174.0, 69.0, entities.PositionStriker, 11},
			{"Fahri Syamsuddin", 177.0, 73.0, entities.PositionStriker, 14},
		},
		// 7: Bali Island FC
		{
			{"Made Suarjana", 180.0, 76.0, entities.PositionGoalkeeper, 1},
			{"Wayan Wirawan", 177.0, 73.0, entities.PositionDefender, 2},
			{"Ketut Suartana", 175.0, 71.0, entities.PositionDefender, 4},
			{"Nyoman Gede", 178.0, 74.0, entities.PositionDefender, 5},
			{"Putu Agus", 173.0, 69.0, entities.PositionMidfielder, 7},
			{"Made Ari", 174.0, 70.0, entities.PositionMidfielder, 8},
			{"Wayan Dika", 172.0, 68.0, entities.PositionMidfielder, 6},
			{"Kadek Dwi", 175.0, 70.0, entities.PositionStriker, 9},
			{"Gede Bayu", 176.0, 72.0, entities.PositionStriker, 10},
			{"Komang Arta", 174.0, 68.0, entities.PositionStriker, 11},
			{"Putu Eka", 177.0, 73.0, entities.PositionStriker, 13},
		},
	}

	var allPlayers []*entities.Player
	playersByTeam := make([][]*entities.Player, len(teams))
	for i, teamDefs := range defs {
		for _, d := range teamDefs {
			p := &entities.Player{
				TeamID:       teams[i].ID,
				Name:         d.name,
				Height:       d.height,
				Weight:       d.weight,
				Position:     d.position,
				JerseyNumber: d.jerseyNumber,
			}
			allPlayers = append(allPlayers, p)
			playersByTeam[i] = append(playersByTeam[i], p)
		}
	}
	if err := db.Create(&allPlayers).Error; err != nil {
		return err
	}
	log.Printf("[seeder] %d players created", len(allPlayers))

	// ─── Matches ──────────────────────────────────────────────────────────────
	// Indeks pemain per tim:
	//   [0]=GK, [1][2][3]=DEF, [4][5][6]=MID, [7][8][9][10]=FWD
	type matchSeed struct {
		date      time.Time
		homeIdx   int
		awayIdx   int
		status    string
		homeScore int
		awayScore int
		goals     []struct{ teamIdx, playerIdx, minute int }
	}

	matchSeeds := []matchSeed{
		// ── Round 1 ─────────────────────────────────────────────────────────
		{
			date:    time.Date(2025, 4, 5, 19, 0, 0, 0, time.UTC),
			homeIdx: 0, awayIdx: 1, status: entities.MatchStatusCompleted,
			homeScore: 2, awayScore: 1,
			goals: []struct{ teamIdx, playerIdx, minute int }{
				{0, 7, 23}, {1, 7, 45}, {0, 8, 67},
			},
		},
		{
			date:    time.Date(2025, 4, 5, 15, 0, 0, 0, time.UTC),
			homeIdx: 2, awayIdx: 3, status: entities.MatchStatusCompleted,
			homeScore: 1, awayScore: 2,
			goals: []struct{ teamIdx, playerIdx, minute int }{
				{2, 7, 30}, {3, 7, 55}, {3, 7, 78},
			},
		},
		{
			date:    time.Date(2025, 4, 6, 19, 0, 0, 0, time.UTC),
			homeIdx: 4, awayIdx: 5, status: entities.MatchStatusCompleted,
			homeScore: 3, awayScore: 1,
			goals: []struct{ teamIdx, playerIdx, minute int }{
				{4, 7, 15}, {4, 8, 38}, {5, 9, 60}, {4, 9, 85},
			},
		},
		{
			date:    time.Date(2025, 4, 6, 15, 0, 0, 0, time.UTC),
			homeIdx: 6, awayIdx: 7, status: entities.MatchStatusCompleted,
			homeScore: 0, awayScore: 0,
			goals: []struct{ teamIdx, playerIdx, minute int }{},
		},
		// ── Round 2 ─────────────────────────────────────────────────────────
		{
			date:    time.Date(2025, 4, 13, 19, 0, 0, 0, time.UTC),
			homeIdx: 1, awayIdx: 2, status: entities.MatchStatusCompleted,
			homeScore: 2, awayScore: 2,
			goals: []struct{ teamIdx, playerIdx, minute int }{
				{1, 7, 12}, {2, 8, 34}, {1, 9, 70}, {2, 7, 88},
			},
		},
		{
			date:    time.Date(2025, 4, 13, 15, 0, 0, 0, time.UTC),
			homeIdx: 0, awayIdx: 4, status: entities.MatchStatusCompleted,
			homeScore: 1, awayScore: 0,
			goals: []struct{ teamIdx, playerIdx, minute int }{
				{0, 10, 55},
			},
		},
		{
			date:    time.Date(2025, 4, 14, 19, 0, 0, 0, time.UTC),
			homeIdx: 3, awayIdx: 6, status: entities.MatchStatusCompleted,
			homeScore: 2, awayScore: 1,
			goals: []struct{ teamIdx, playerIdx, minute int }{
				{3, 8, 20}, {6, 7, 50}, {3, 7, 90},
			},
		},
		{
			date:    time.Date(2025, 4, 14, 15, 0, 0, 0, time.UTC),
			homeIdx: 5, awayIdx: 7, status: entities.MatchStatusCompleted,
			homeScore: 0, awayScore: 1,
			goals: []struct{ teamIdx, playerIdx, minute int }{
				{7, 9, 72},
			},
		},
		// ── Round 3 ─────────────────────────────────────────────────────────
		{
			date:    time.Date(2025, 4, 20, 19, 0, 0, 0, time.UTC),
			homeIdx: 2, awayIdx: 0, status: entities.MatchStatusCompleted,
			homeScore: 1, awayScore: 3,
			goals: []struct{ teamIdx, playerIdx, minute int }{
				{0, 7, 10}, {0, 8, 33}, {2, 7, 60}, {0, 9, 80},
			},
		},
		{
			date:    time.Date(2025, 4, 20, 15, 0, 0, 0, time.UTC),
			homeIdx: 7, awayIdx: 4, status: entities.MatchStatusCompleted,
			homeScore: 2, awayScore: 2,
			goals: []struct{ teamIdx, playerIdx, minute int }{
				{7, 7, 25}, {4, 8, 40}, {7, 8, 65}, {4, 9, 82},
			},
		},
		{
			date:    time.Date(2025, 4, 21, 19, 0, 0, 0, time.UTC),
			homeIdx: 5, awayIdx: 3, status: entities.MatchStatusCompleted,
			homeScore: 1, awayScore: 1,
			goals: []struct{ teamIdx, playerIdx, minute int }{
				{5, 7, 35}, {3, 10, 78},
			},
		},
		{
			date:    time.Date(2025, 4, 21, 15, 0, 0, 0, time.UTC),
			homeIdx: 6, awayIdx: 1, status: entities.MatchStatusCompleted,
			homeScore: 0, awayScore: 2,
			goals: []struct{ teamIdx, playerIdx, minute int }{
				{1, 8, 44}, {1, 7, 90},
			},
		},
		// ── Round 4 (scheduled) ──────────────────────────────────────────────
		{
			date:    time.Date(2025, 6, 1, 19, 0, 0, 0, time.UTC),
			homeIdx: 0, awayIdx: 3, status: entities.MatchStatusScheduled,
		},
		{
			date:    time.Date(2025, 6, 1, 15, 0, 0, 0, time.UTC),
			homeIdx: 1, awayIdx: 4, status: entities.MatchStatusScheduled,
		},
		{
			date:    time.Date(2025, 6, 2, 19, 0, 0, 0, time.UTC),
			homeIdx: 2, awayIdx: 5, status: entities.MatchStatusScheduled,
		},
		{
			date:    time.Date(2025, 6, 2, 15, 0, 0, 0, time.UTC),
			homeIdx: 6, awayIdx: 7, status: entities.MatchStatusScheduled,
		},
	}

	totalGoals := 0
	for _, ms := range matchSeeds {
		match := &entities.Match{
			MatchDate:  ms.date,
			HomeTeamID: teams[ms.homeIdx].ID,
			AwayTeamID: teams[ms.awayIdx].ID,
			Status:     ms.status,
		}
		if err := db.Create(match).Error; err != nil {
			return err
		}

		if ms.status == entities.MatchStatusCompleted {
			result := &entities.MatchResult{
				MatchID:   match.ID,
				HomeScore: ms.homeScore,
				AwayScore: ms.awayScore,
			}
			if err := db.Create(result).Error; err != nil {
				return err
			}

			var goals []*entities.Goal
			for _, g := range ms.goals {
				goals = append(goals, &entities.Goal{
					MatchID:  match.ID,
					PlayerID: playersByTeam[g.teamIdx][g.playerIdx].ID,
					Minute:   g.minute,
				})
			}
			if len(goals) > 0 {
				if err := db.Create(&goals).Error; err != nil {
					return err
				}
				totalGoals += len(goals)
			}
		}
	}

	completed := 0
	scheduled := 0
	for _, ms := range matchSeeds {
		if ms.status == entities.MatchStatusCompleted {
			completed++
		} else {
			scheduled++
		}
	}
	log.Printf("[seeder] %d matches created (%d completed, %d scheduled), %d goals recorded",
		len(matchSeeds), completed, scheduled, totalGoals)

	return nil
}
