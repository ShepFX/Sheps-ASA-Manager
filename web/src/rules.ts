/** The game's settings, grouped the way a server owner thinks about them. */
export type Rule = {
  file: 'gus' | 'game'
  key: string
  label: string
  help: string
  type: 'bool' | 'num' | 'int' | 'text'
  def: string
  max?: number
  section?: string
}
const sections = { gus: 'ServerSettings', game: '/script/shootergame.shootergamemode' }
export const sectionOf = (r: Pick<Rule, 'file' | 'section'>) => r.section ?? sections[r.file]

const make = (file: Rule['file']) => ({
  bool: (key: string, label: string, help: string, def = false): Rule => ({ file, key, label, help, type: 'bool', def: def ? 'True' : 'False' }),
  num: (key: string, label: string, help: string, def = 1, max = 10): Rule => ({ file, key, label, help, type: 'num', def: String(def), max }),
  int: (key: string, label: string, help: string, def: number): Rule => ({ file, key, label, help, type: 'int', def: String(def) }),
  text: (key: string, label: string, help: string): Rule => ({ file, key, label, help, type: 'text', def: '' }),
})
const g = make('gus')
const m = make('game')

export const groups: { name: string; rules: Rule[] }[] = [
  {
    name: 'Basics',
    rules: [
      g.bool('ServerPVE', 'PvE', "Players can't harm each other or their structures."),
      g.num('DifficultyOffset', 'Difficulty offset', 'Position between the lowest and highest difficulty.', 1, 1),
      g.num('OverrideOfficialDifficulty', 'Maximum difficulty', 'Wild creatures reach 30 levels per point, so 5 means level 150. 0 uses the map default.', 0, 10),
      g.num('XPMultiplier', 'Experience', 'Experience from everything.', 1, 20),
      g.num('HarvestAmountMultiplier', 'Harvest amount', 'Resources gained per hit.', 1, 20),
      g.num('HarvestHealthMultiplier', 'Resource health', 'How many hits a tree or rock takes before it is gone.'),
      g.num('TamingSpeedMultiplier', 'Taming speed', 'Higher is faster.', 1, 30),
      g.num('ResourcesRespawnPeriodMultiplier', 'Resource respawn time', 'Lower brings trees and rocks back sooner.'),
      g.num('ItemStackSizeMultiplier', 'Stack size', 'Multiplies how many items fit in one stack.', 1, 20),
      g.num('AutoSavePeriodMinutes', 'Autosave interval', 'Minutes between saves.', 15, 60),
      m.bool('bUseSingleplayerSettings', 'Single-player balance', 'Applies the boosted rates used in solo games on top of these settings.'),
      g.bool('ServerHardcore', 'Hardcore', 'Characters return to level 1 when they die.'),
    ],
  },
  {
    name: 'Day and weather',
    rules: [
      g.num('DayCycleSpeedScale', 'Day cycle speed', 'Overall speed of time.'),
      g.num('DayTimeSpeedScale', 'Daytime speed', 'Lower makes days longer.'),
      g.num('NightTimeSpeedScale', 'Night-time speed', 'Higher makes nights shorter.'),
      g.bool('DisableWeatherFog', 'No fog', 'Turns off fog weather.'),
    ],
  },
  {
    name: 'Players',
    rules: [
      g.num('PlayerDamageMultiplier', 'Damage dealt', 'Damage players deal.'),
      g.num('PlayerResistanceMultiplier', 'Damage taken', 'Lower makes players tougher.'),
      g.num('PlayerCharacterFoodDrainMultiplier', 'Hunger', 'Lower means food lasts longer.'),
      g.num('PlayerCharacterWaterDrainMultiplier', 'Thirst', 'Lower means water lasts longer.'),
      g.num('PlayerCharacterStaminaDrainMultiplier', 'Stamina use', 'Lower means stamina lasts longer.'),
      g.num('PlayerCharacterHealthRecoveryMultiplier', 'Health recovery', 'Higher heals faster.'),
      g.num('OxygenSwimSpeedStatMultiplier', 'Swim speed from oxygen', 'Swim speed gained per oxygen level.'),
      m.num('MaxFallSpeedMultiplier', 'Safe fall speed', 'Higher lets players fall further without damage.'),
      m.num('CraftingSkillBonusMultiplier', 'Crafting skill bonus', 'Effect of the crafting skill on item quality.'),
      m.bool('bAllowUnlimitedRespecs', 'Unlimited Mindwipe', 'Removes the cooldown on Mindwipe Tonic.'),
      m.bool('bAllowSpeedLeveling', 'Movement speed levels', 'Lets players put levels into movement speed.'),
      g.bool('AllowThirdPersonPlayer', 'Third person', 'Allows the third person camera.', true),
      g.bool('ServerCrosshair', 'Crosshair', 'Shows the crosshair.', true),
      g.bool('AllowHitMarkers', 'Hit markers', 'Shows a marker when a ranged attack lands.', true),
      g.bool('ShowFloatingDamageText', 'Damage numbers', 'Shows damage as floating numbers.'),
      g.bool('ShowMapPlayerLocation', 'Position on the map', 'Shows players where they are on the map.', true),
      g.bool('ServerForceNoHUD', 'No HUD', 'Hides the HUD for everyone.'),
      g.bool('PreventSpawnAnimations', 'Skip the wake-up animation', 'Players can move at once after spawning.'),
      g.bool('PreventDiseases', 'No diseases', 'Turns off diseases.'),
      g.bool('NonPermanentDiseases', 'Diseases end on respawn', 'Permanent diseases clear when a player respawns.'),
      g.int('ImplantSuicideCD', 'Implant respawn cooldown', 'Seconds between uses of the implant respawn.', 28800),
      g.int('KickIdlePlayersPeriod', 'Idle time limit', 'Seconds before an idle player is kicked. Needs the -EnableIdlePlayerKick launch argument.', 3600),
      m.bool('bDisablePhotoMode', 'No photo mode', 'Turns off photo mode.'),
      m.num('HairGrowthSpeedMultiplier', 'Hair growth', '0 stops hair from growing.', 0),
    ],
  },
  {
    name: 'Creatures',
    rules: [
      g.num('DinoDamageMultiplier', 'Damage dealt', 'Damage wild creatures deal.'),
      g.num('DinoResistanceMultiplier', 'Damage taken', 'Lower makes wild creatures tougher.'),
      g.num('DinoCharacterFoodDrainMultiplier', 'Hunger', 'Also speeds up or slows down taming.'),
      g.num('DinoCharacterStaminaDrainMultiplier', 'Stamina use', 'Lower means stamina lasts longer.'),
      g.num('DinoCharacterHealthRecoveryMultiplier', 'Health recovery', 'Higher heals faster.'),
      g.num('RaidDinoCharacterFoodDrainMultiplier', 'Titanosaur hunger', 'Hunger of raid creatures such as the Titanosaur.'),
      g.bool('AllowRaidDinoFeeding', 'Feed Titanosaurs', 'Lets tamed Titanosaurs eat, so they no longer starve.'),
      g.int('MaxTamedDinos', 'Tame limit for the server', 'Most tamed creatures on the whole server.', 5000),
      g.int('MaxPersonalTamedDinos', 'Tame limit per tribe', '0 means no limit.', 0),
      g.bool('AllowFlyerCarryPvE', 'Flyers can carry in PvE', 'Flying mounts can pick up wild creatures.'),
      m.bool('bAllowFlyerSpeedLeveling', 'Flyer speed levels', 'Lets flyers put levels into movement speed.'),
      m.int('DestroyTamesOverLevelClamp', 'Maximum tame level', 'Tames above this level are deleted at start. 0 turns this off.', 0),
      g.bool('DisableDinoDecayPvE', 'No tame decay', 'Abandoned tames can never be claimed in PvE.'),
      g.num('PvEDinoDecayPeriodMultiplier', 'Tame decay time', 'Higher gives owners longer before a tame can be claimed.'),
      g.bool('DisableCryopodEnemyCheck', 'Cryopods near enemies', 'Allows releasing creatures with enemies nearby.'),
      g.bool('DisableCryopodFridgeRequirement', 'Cryopods anywhere', 'Allows releasing creatures without a cryofridge nearby.'),
      g.bool('AllowCryoFridgeOnSaddle', 'Cryofridge on platforms', 'Allows cryofridges on platform saddles and rafts.'),
      g.bool('ForceGachaUnhappyInCaves', 'Gachas unhappy in caves', 'Gachas become unhappy inside caves.', true),
    ],
  },
  {
    name: 'Breeding',
    rules: [
      m.num('MatingIntervalMultiplier', 'Time between matings', 'Lower lets creatures mate again sooner.'),
      m.num('MatingSpeedMultiplier', 'Mating speed', 'Higher is faster.', 1, 30),
      m.num('EggHatchSpeedMultiplier', 'Hatching speed', 'Higher is faster. Also applies to gestation.', 1, 50),
      m.num('BabyMatureSpeedMultiplier', 'Maturing speed', 'Higher is faster.', 1, 100),
      m.num('BabyFoodConsumptionSpeedMultiplier', 'Baby hunger', 'Lower means babies eat less.'),
      m.num('BabyCuddleIntervalMultiplier', 'Time between cuddles', 'Lower this when babies mature faster, so there is time to imprint.'),
      m.num('BabyImprintAmountMultiplier', 'Imprint per cuddle', 'Higher gives more imprint each time.', 1, 50),
      m.num('BabyImprintingStatScaleMultiplier', 'Imprint stat bonus', 'Effect of imprinting on stats.'),
      m.num('BabyCuddleGracePeriodMultiplier', 'Cuddle grace period', 'Higher forgives late cuddles for longer.'),
      m.num('BabyCuddleLoseImprintQualitySpeedMultiplier', 'Imprint loss', 'How fast imprint drops after a missed cuddle.'),
      g.bool('AllowAnyoneBabyImprintCuddle', 'Anyone can cuddle', 'Not only the player who started imprinting.'),
      g.bool('DisableImprintDinoBuff', 'No imprint bonus', 'Removes the damage bonus for the imprinter.'),
      g.bool('PreventMateBoost', 'No mate boost', 'Turns off the mate boost.'),
      m.num('LayEggIntervalMultiplier', 'Time between eggs', 'Lower gives more unfertilised eggs.'),
      m.num('PoopIntervalMultiplier', 'Time between droppings', 'Lower gives more fertiliser.'),
    ],
  },
  {
    name: 'Experience',
    rules: [
      m.num('KillXPMultiplier', 'Killing', 'Experience from kills.', 1, 20),
      m.num('HarvestXPMultiplier', 'Harvesting', 'Experience from gathering.', 1, 20),
      m.num('CraftXPMultiplier', 'Crafting', 'Experience from crafting.', 1, 20),
      m.num('GenericXPMultiplier', 'Over time', 'Experience gained just by playing.', 1, 20),
      m.num('SpecialXPMultiplier', 'Special events', 'Experience from special events.', 1, 20),
    ],
  },
  {
    name: 'Structures',
    rules: [
      g.num('StructureResistanceMultiplier', 'Damage taken', 'Lower makes structures tougher.'),
      g.int('TheMaxStructuresInRange', 'Structure limit', 'Most structures within one area.', 10500),
      g.num('PerPlatformMaxStructuresMultiplier', 'Platform structure limit', 'For platform saddles and rafts.'),
      g.num('PlatformSaddleBuildAreaBoundsMultiplier', 'Platform build area', 'Higher allows building further from the platform.'),
      g.num('StructurePickupTimeAfterPlacement', 'Pickup window', 'Seconds after placing during which a structure can be picked up.', 30, 600),
      g.num('StructurePickupHoldDuration', 'Pickup hold time', 'Seconds to hold the key. 0 is instant.', 0.5, 5),
      g.bool('AlwaysAllowStructurePickup', 'Pick up any time', 'Removes the pickup window.'),
      g.num('StructurePreventResourceRadiusMultiplier', 'Resource blocking range', 'Lower lets resources grow closer to structures.'),
      m.num('ResourceNoReplenishRadiusStructures', 'Respawn distance from structures', 'Lower lets resources return closer to structures.'),
      m.num('ResourceNoReplenishRadiusPlayers', 'Respawn distance from players', 'Lower lets resources return closer to players.'),
      m.bool('bDisableStructurePlacementCollision', 'Build into terrain', 'Structures may clip into the ground.'),
      m.bool('bIgnoreStructuresPreventionVolumes', 'Build in restricted areas', 'Allows building in zones that normally block it.'),
      g.bool('AllowCaveBuildingPvE', 'Cave building in PvE', 'Allows building in caves.'),
      g.bool('AllowCaveBuildingPvP', 'Cave building in PvP', 'Allows building in caves.', true),
      g.bool('DisableStructureDecayPvE', 'No structure decay', 'Abandoned structures never decay in PvE.'),
      g.bool('ForceAllStructureLocking', 'Lock by default', 'New structures start locked.'),
      g.bool('OverrideStructurePlatformPrevention', 'Turrets on platforms', 'Allows turrets and spikes on platform saddles.'),
      g.bool('PvEAllowStructuresAtSupplyDrops', 'Build at supply drops', 'Allows building near supply drops in PvE.'),
      m.int('LimitGeneratorsNum', 'Generator limit', 'Most generators within range of each other.', 3),
      m.int('LimitGeneratorsRange', 'Generator range', 'The range used by the generator limit.', 15000),
    ],
  },
  {
    name: 'Items and crops',
    rules: [
      m.num('GlobalSpoilingTimeMultiplier', 'Spoiling time', 'Higher keeps food fresh for longer.'),
      m.num('GlobalItemDecompositionTimeMultiplier', 'Dropped item time', 'Higher keeps dropped items around for longer.'),
      m.num('CropGrowthSpeedMultiplier', 'Crop growth', 'Higher is faster.'),
      m.num('CropDecaySpeedMultiplier', 'Crop decay', 'Lower means crops last longer.'),
      m.num('CustomRecipeEffectivenessMultiplier', 'Custom recipe strength', 'Effect of custom recipes.'),
      m.num('CustomRecipeSkillMultiplier', 'Custom recipe skill', 'Effect of crafting skill on custom recipes.'),
      g.bool('RandomSupplyCratePoints', 'Random supply drops', 'Supply drops land in random places.'),
      g.bool('ClampItemSpoilingTimes', 'Limit spoiling times', 'Stops mods from extending spoil times.'),
      g.bool('ClampResourceHarvestDamage', 'Limit harvest damage', 'Caps the damage used to work out harvest amounts.'),
    ],
  },
  {
    name: 'PvP and tribes',
    rules: [
      m.bool('bDisableFriendlyFire', 'No friendly fire', "Tribe members can't hurt each other."),
      m.bool('bPvEDisableFriendlyFire', 'No friendly fire in PvE', "Tribe members can't hurt each other on PvE servers."),
      g.bool('PreventOfflinePvP', 'Offline raid protection', 'Protects bases while the whole tribe is offline.'),
      g.num('PreventOfflinePvPInterval', 'Protection delay', 'Seconds after logging out before protection starts.', 0, 3600),
      g.bool('PreventTribeAlliances', 'No alliances', "Tribes can't form alliances."),
      g.num('TribeNameChangeCooldown', 'Tribe rename cooldown', 'Minutes between name changes.', 15, 1440),
      g.bool('PvPDinoDecay', 'Tame decay in PvP', 'Abandoned tames can be claimed in PvP.'),
      g.bool('EnablePvPGamma', 'Gamma in PvP', 'Allows the gamma command.'),
      g.bool('DisablePvEGamma', 'No gamma in PvE', 'Blocks the gamma command.'),
      g.bool('AllowHideDamageSourceFromLogs', 'Hide attackers in logs', 'Tribe logs leave out who caused damage.', true),
      g.bool('AllowMultipleAttachedC4', 'Several C4 per creature', 'Allows more than one C4 on a creature.'),
    ],
  },
  {
    name: 'Chat and admin',
    rules: [
      g.bool('globalVoiceChat', 'Global voice chat', 'Everyone hears everyone.'),
      g.bool('ProximityChat', 'Nearby chat only', 'Text chat only reaches nearby players.'),
      g.bool('DontAlwaysNotifyPlayerJoined', 'No join messages', 'Turns off the message when someone joins.'),
      g.bool('AdminLogging', 'Announce admin commands', 'Shows admin commands in chat.'),
      { ...g.text('Message', 'Welcome message', 'Shown to everyone who joins.'), section: 'MessageOfTheDay' },
      { ...g.int('Duration', 'Welcome message time', 'Seconds it stays on screen.', 20), section: 'MessageOfTheDay' },
      g.text('BanListURL', 'Shared ban list address', 'The game downloads bans from here.'),
    ],
  },
  {
    name: 'Transfers',
    rules: [
      g.bool('NoTributeDownloads', 'Block all downloads', 'Nothing can be brought in from other servers.'),
      g.bool('PreventDownloadSurvivors', 'Block incoming survivors', "Characters can't transfer in."),
      g.bool('PreventDownloadItems', 'Block incoming items', "Items can't transfer in."),
      g.bool('PreventDownloadDinos', 'Block incoming creatures', "Creatures can't transfer in."),
      g.bool('PreventUploadSurvivors', 'Block outgoing survivors', "Characters can't transfer out."),
      g.bool('PreventUploadItems', 'Block outgoing items', "Items can't transfer out."),
      g.bool('PreventUploadDinos', 'Block outgoing creatures', "Creatures can't transfer out."),
      g.bool('CrossARKAllowForeignDinoDownloads', 'Foreign creatures on Aberration', 'Allows creatures that Aberration normally blocks.'),
      g.int('MaxTributeDinos', 'Upload slots for creatures', 'Most creatures one player can upload.', 20),
      g.int('MaxTributeItems', 'Upload slots for items', 'Most items one player can upload.', 50),
    ],
  },
]

export const stats = ['Health', 'Stamina', 'Torpidity', 'Oxygen', 'Food', 'Water', 'Temperature', 'Weight', 'Melee damage', 'Movement speed', 'Fortitude', 'Crafting speed']
export const statColumns = [
  { id: 'Player', name: 'Players' },
  { id: 'DinoWild', name: 'Wild creatures' },
  { id: 'DinoTamed', name: 'Tamed, per level' },
  { id: 'DinoTamed_Add', name: 'Tamed, flat bonus' },
  { id: 'DinoTamed_Affinity', name: 'Tamed, affinity' },
]
/** The game's own per-level scaling, where it isn't 1. */
const statDefaults: Record<string, Record<number, string>> = {
  DinoTamed: { 0: '0.2', 8: '0.17' },
  DinoTamed_Add: { 0: '0.14', 8: '0.14' },
  DinoTamed_Affinity: { 0: '0.44', 8: '0.44' },
}
export const statDefault = (col: string, i: number) => statDefaults[col]?.[i] ?? '1'
