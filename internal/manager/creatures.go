package manager

import "strings"

// creatureFolders says where the game keeps each creature the picker offers. The game only
// finds a creature by its short name when the current map already uses it, so one from
// another map has to be written as a full path.
var creatureFolders = map[string]string{
	"Deathworm_Character_BP_C":          "ScorchedEarth/Dinos/DeathWorm",
	"Fasola_Character_BP_C":             "ASA/Dinos/Fasolasuchus",
	"Wyvern_Character_BP_Fire_C":        "ScorchedEarth/Dinos/Wyvern",
	"Jerboa_Character_BP_C":             "ScorchedEarth/Dinos/Jerboa",
	"Wyvern_Character_BP_Lightning_C":   "ScorchedEarth/Dinos/Wyvern",
	"Moth_Character_BP_C":               "ScorchedEarth/Dinos/Moth",
	"Mantis_Character_BP_C":             "ScorchedEarth/Dinos/Mantis",
	"camelsaurus_Character_BP_C":        "ScorchedEarth/Dinos/Camelsaurus",
	"Wyvern_Character_BP_Poison_C":      "ScorchedEarth/Dinos/Wyvern",
	"RockGolem_Character_BP_C":          "ScorchedEarth/Dinos/RockGolem",
	"SpineyLizard_Character_BP_C":       "ScorchedEarth/Dinos/SpineyLizard",
	"Vulture_Character_BP_C":            "ScorchedEarth/Dinos/Vulture",
	"Bison_Character_BP_C":              "ASA/Dinos/Bison",
	"Griffin_Character_BP_C":            "PrimalEarth/Dinos/Griffin",
	"Wyvern_Character_BP_Ice_C":         "ASA/Dinos/IceWyvern",
	"Basilisk_Character_BP_C":           "Aberration/Dinos/Basilisk",
	"LanternPug_Character_BP_C":         "Aberration/Dinos/LanternPug",
	"LanternBird_Character_BP_C":        "Aberration/Dinos/LanternBird",
	"LanternLizard_Character_BP_C":      "Aberration/Dinos/LanternLizard",
	"Crab_Character_BP_C":               "Aberration/Dinos/Crab",
	"CaveWolf_Character_BP_C":           "Aberration/Dinos/CaveWolf",
	"Xenomorph_Character_BP_Male_C":     "Aberration/Dinos/Nameless",
	"RockDrake_Character_BP_C":          "Aberration/Dinos/RockDrake",
	"MoleRat_Character_BP_C":            "Aberration/Dinos/MoleRat",
	"LanternGoat_Character_BP_C":        "Aberration/Dinos/LanternGoat",
	"Enforcer_Character_BP_C":           "Extinction/Dinos/Enforcer",
	"Gacha_Character_BP_C":              "Extinction/Dinos/Gacha",
	"GasBags_Character_BP_C":            "Extinction/Dinos/GasBag",
	"IceJumper_Character_BP_C":          "Extinction/Dinos/IceJumper",
	"Scout_Character_BP_C":              "Extinction/Dinos/Scout",
	"Owl_Character_BP_C":                "Extinction/Dinos/Owl",
	"Spindles_Character_BP_C":           "Extinction/Dinos/Spindles",
	"Deinonychus_Character_BP_C":        "PrimalEarth/Dinos/Raptor/Uberraptor",
	"BogSpider_Character_BP_C":          "Genesis/Dinos/BogSpider",
	"Shapeshifter_Small_Character_BP_C": "Genesis/Dinos/Shapeshifter/Shapeshifter_Small",
	"Cherufe_Character_BP_C":            "Genesis/Dinos/Cherufe",
}

// creaturePath is the full name of a creature class, or the short one if its place is unknown.
func creaturePath(class string) string {
	folder := creatureFolders[class]
	if folder == "" {
		return class
	}
	return "/Game/" + folder + "/" + strings.TrimSuffix(class, "_C") + "." + class
}
