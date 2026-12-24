package seed

import "ogs/internal/publisher/dto"

const coverBaseURL = "https://shared.akamai.steamstatic.com/store_item_assets/steam/apps/"

const (
	larian       = "Larian Studios"
	valve        = "Valve"
	rockstar     = "Rockstar Games"
	fromSoftware = "FromSoftware"
	tobyFox      = "Toby Fox"
	capcom       = "Capcom"
)

const (
	action           = "Action"
	adventure        = "Adventure"
	battleRoyale     = "Battle royale"
	cardGame         = "Card game"
	casual           = "Casual"
	cityBuilder      = "City builder"
	coop             = "Co-op"
	fighting         = "Fighting"
	firstPerson      = "First-person shooter"
	hackAndSlash     = "Hack and slash"
	horror           = "Horror"
	indie            = "Indie"
	metroidvania     = "Metroidvania"
	mmo              = "MMO"
	moba             = "MOBA"
	multiplayer      = "Multiplayer"
	openWorld        = "Open world"
	party            = "Party"
	platformer       = "Platformer"
	puzzle           = "Puzzle"
	racing           = "Racing"
	realTimeStrategy = "Real-time strategy"
	rhythm           = "Rhythm"
	roguelike        = "Roguelike"
	rolePlaying      = "Role-playing"
	sandbox          = "Sandbox"
	simulation       = "Simulation"
	soulslike        = "Soulslike"
	sports           = "Sports"
	stealth          = "Stealth"
	strategy         = "Strategy"
	survival         = "Survival"
	survivalHorror   = "Survival horror"
	thirdPerson      = "Third-person shooter"
	towerDefense     = "Tower defense"
	turnBased        = "Turn-based"
	virtualReality   = "Virtual reality"
	visualNovel      = "Visual novel"
)

type gameEntry struct {
	title       string
	publisher   string
	description string
	price       int64
	released    string
	ageRating   string
	genres      []string
	cover       string
}

var genreCatalog = []string{
	action, adventure, battleRoyale, cardGame, casual, cityBuilder, coop, fighting, firstPerson, hackAndSlash,
	horror, indie, metroidvania, mmo, moba, multiplayer, openWorld, party, platformer, puzzle, racing,
	realTimeStrategy, rhythm, roguelike, rolePlaying, sandbox, simulation, soulslike, sports, stealth, strategy,
	survival, survivalHorror, thirdPerson, towerDefense, turnBased, virtualReality, visualNovel,
}

var publisherCatalog = []dto.CreatePublisherRequest{
	{Name: larian, Website: "https://larian.com", Description: "Belgian studio behind the Divinity series and Baldur's Gate 3, known for role-playing games that let you solve problems your own way."},
	{Name: valve, Website: "https://www.valvesoftware.com", Description: "The studio behind Half-Life, Portal, Counter-Strike, Left 4 Dead, Team Fortress and Dota 2."},
	{Name: rockstar, Website: "https://www.rockstargames.com", Description: "Makers of Grand Theft Auto and Red Dead Redemption, big open worlds with a sharp sense of satire."},
	{Name: fromSoftware, Website: "https://www.fromsoftware.jp", Description: "Japanese studio behind Dark Souls, Sekiro, Elden Ring and Armored Core, known for demanding combat and worlds worth piecing together."},
	{Name: tobyFox, Website: "https://undertale.com", Description: "Independent developer and composer of Undertale and Deltarune."},
	{Name: capcom, Website: "https://www.capcom.com", Description: "Japanese publisher of Resident Evil, Monster Hunter, Street Fighter and Devil May Cry."},
}
