/**
 * Creatures that don't live on every map, and the areas each map offers.
 * Class and area names come from the ARK wiki's Creature IDs and Spawn entries pages.
 * Deinonychus is left out: it never appeared on a real server, with the path that every source gives.
 */
type Habitat = 'beach' | 'grass' | 'forest' | 'mountain' | 'snow' | 'swamp' | 'desert'
export type Creature = { id: string; name: string; from: string; lives: Habitat[]; danger?: boolean }

const list = (from: string, rows: [string, string, Habitat[], boolean?][]): Creature[] => rows.map(([name, id, lives, danger]) => ({ from, name, id: id + '_C', lives, danger }))

export const creatures: Creature[] = [
  ...list('ScorchedEarth_WP', [
    ['Deathworm', 'Deathworm_Character_BP', ['desert'], true],
    ['Fasolasuchus', 'Fasola_Character_BP', ['desert']],
    ['Fire Wyvern', 'Wyvern_Character_BP_Fire', ['mountain'], true],
    ['Jerboa', 'Jerboa_Character_BP', ['desert', 'grass']],
    ['Lightning Wyvern', 'Wyvern_Character_BP_Lightning', ['mountain'], true],
    ['Lymantria', 'Moth_Character_BP', ['desert', 'forest']],
    ['Mantis', 'Mantis_Character_BP', ['desert', 'forest']],
    ['Morellatops', 'camelsaurus_Character_BP', ['desert', 'grass']],
    ['Poison Wyvern', 'Wyvern_Character_BP_Poison', ['mountain'], true],
    ['Rock Elemental', 'RockGolem_Character_BP', ['mountain', 'desert'], true],
    ['Thorny Dragon', 'SpineyLizard_Character_BP', ['desert', 'grass']],
    ['Vulture', 'Vulture_Character_BP', ['desert', 'grass']],
  ]),
  ...list('Ragnarok_WP', [
    ['Bison', 'Bison_Character_BP', ['grass', 'snow']],
    ['Griffin', 'Griffin_Character_BP', ['mountain']],
    ['Ice Wyvern', 'Wyvern_Character_BP_Ice', ['snow'], true],
  ]),
  ...list('Aberration_WP', [
    ['Basilisk', 'Basilisk_Character_BP', ['swamp', 'forest'], true],
    ['Bulbdog', 'LanternPug_Character_BP', ['forest']],
    ['Featherlight', 'LanternBird_Character_BP', ['forest']],
    ['Glowtail', 'LanternLizard_Character_BP', ['forest']],
    ['Karkinos', 'Crab_Character_BP', ['swamp', 'beach'], true],
    ['Ravager', 'CaveWolf_Character_BP', ['forest', 'mountain']],
    ['Reaper King', 'Xenomorph_Character_BP_Male', ['mountain'], true],
    ['Rock Drake', 'RockDrake_Character_BP', ['mountain'], true],
    ['Roll Rat', 'MoleRat_Character_BP', ['forest']],
    ['Shinehorn', 'LanternGoat_Character_BP', ['forest']],
  ]),
  ...list('Extinction_WP', [
    ['Enforcer', 'Enforcer_Character_BP', ['mountain'], true],
    ['Gacha', 'Gacha_Character_BP', ['forest', 'grass']],
    ['Gasbags', 'GasBags_Character_BP', ['desert', 'grass']],
    ['Managarmr', 'IceJumper_Character_BP', ['snow'], true],
    ['Scout', 'Scout_Character_BP', ['mountain']],
    ['Snow Owl', 'Owl_Character_BP', ['snow', 'forest']],
    ['Velonasaur', 'Spindles_Character_BP', ['desert', 'grass']],
  ]),
  ...list('Genesis_WP', [
    ['Bloodstalker', 'BogSpider_Character_BP', ['swamp'], true],
    ['Ferox', 'Shapeshifter_Small_Character_BP', ['snow', 'forest'], true],
    ['Magmasaur', 'Cherufe_Character_BP', ['mountain'], true],
  ]),
]

export type Area = { id: string; name: string; kind: Habitat }
const area = (rows: [string, Habitat, string][]): Area[] => rows.map(([name, kind, id]) => ({ name, kind, id: id + '_C' }))
const E = 'DinoSpawnEntries'

export const areas: Record<string, Area[]> = {
  TheIsland_WP: area([
    ['Beaches', 'beach', E + 'Beach'],
    ['Grassland', 'grass', E + 'Grassland'],
    ['Jungle', 'forest', E + 'Jungle'],
    ['Redwoods', 'forest', E + 'Redwoods'],
    ['Mountains', 'mountain', E + 'Mountain'],
    ['Snow', 'snow', E + 'Snow'],
    ['Swamp', 'swamp', E + 'Swamp'],
  ]),
  TheCenter_WP: area([
    ['Beaches', 'beach', E + 'Beach_Generic'],
    ['Grassland', 'grass', E + 'Grassland_Generic'],
    ['Jungle', 'forest', E + 'Jungle_Generic'],
    ['Redwoods', 'forest', E + 'Redwoods_Generic'],
    ['Mountains', 'mountain', E + 'Mountain_Generic'],
    ['Snow', 'snow', E + 'Snow_Generic'],
    ['Swamp', 'swamp', E + 'Swamp_Generic'],
  ]),
  ScorchedEarth_WP: area([
    ['Dunes', 'desert', `SE_${E}Dunes`],
    ['Badlands', 'desert', `SE_${E}Badlands`],
    ['Green desert', 'grass', `SE_${E}GreenDesert`],
    ['Oasis', 'forest', `SE_${E}Oasis`],
    ['Canyons', 'mountain', `SE_${E}Canyons`],
    ['Mountains', 'mountain', `SE_${E}Mountain`],
  ]),
  Ragnarok_WP: area([
    ['Beaches', 'beach', E + 'Beach_Generic'],
    ['Grassland', 'grass', E + 'Grassland_Generic'],
    ['Redwoods', 'forest', E + 'Redwoods_Generic'],
    ['Mountains', 'mountain', E + 'Mountain_Generic'],
    ['Snow', 'snow', E + 'Snow_Generic'],
    ['Swamp', 'swamp', E + 'Swamp_Generic'],
    ['Dunes', 'desert', `SE_${E}Dunes`],
    ['Badlands', 'desert', `SE_${E}Badlands`],
  ]),
  Aberration_WP: area([
    ['Fertile region', 'forest', `AB_${E}_TwitchFertileLand`],
    ['Fertile region, easy part', 'grass', `AB_${E}_TwitchFertileLandEasy`],
    ['Bioluminescent region', 'swamp', `AB_${E}_TwitchBioLand`],
  ]),
  Extinction_WP: area([
    ['Forest dome', 'forest', `Ext_${E}_Forest`],
    ['Desert dome', 'desert', `Ext_${E}_DesertOasis`],
    ['Desert dome mountains', 'mountain', `Ext_${E}_DesertMountain`],
    ['Snow dome', 'snow', `T_Ext_${E}Snow_1`],
    ['Wasteland, easy', 'grass', E + '_Wasteland_Easy'],
    ['Wasteland, medium', 'grass', E + '_Wasteland_Medium'],
  ]),
  Valguero_WP: area([
    ['Beaches', 'beach', E + 'Beach_Generic'],
    ['Chalk hills', 'grass', E + '_ChalkHills_Plains'],
    ['Highlands', 'grass', E + '_Valguero_Scotland'],
    ['Redwoods', 'forest', E + 'Redwoods_Generic'],
    ['Mountains', 'mountain', E + 'Mountain_Generic'],
    ['Snowy forest', 'snow', E + '_Valguero_SnowForest'],
    ['Snowy plains', 'snow', E + '_Valguero_SnowPlains'],
  ]),
  Astraeos_WP: area([
    ['Beaches', 'beach', E + 'Beach_Generic'],
    ['Grassland', 'grass', E + 'Grassland_Astraeos'],
    ['Jungle', 'forest', E + 'Jungle_Generic'],
    ['Redwoods', 'forest', E + 'Redwoods_Generic'],
    ['Mountains', 'mountain', E + 'Mountain_Generic'],
    ['Snow', 'snow', E + 'Snow_Astraeos'],
    ['Swamp', 'swamp', E + 'Swamp_Generic'],
    ['Green desert', 'desert', `AST_${E}GreenDesert`],
  ]),
}

/** Where a creature fits best. Maps without its habitat fall back to mountains, then anything. */
export function suggested(c: Creature, map: string): string[] {
  const all = areas[map] ?? []
  const fit = all.filter((a) => c.lives.includes(a.kind))
  const rough = all.filter((a) => a.kind === 'mountain')
  return (fit.length ? fit : rough.length ? rough : all.slice(0, 1)).map((a) => a.id)
}
