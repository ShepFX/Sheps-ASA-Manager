export const maps: { id: string; name: string; tint: string; mod?: number }[] = [
  { id: 'TheIsland_WP', name: 'The Island', tint: '#4f8a55' },
  { id: 'TheCenter_WP', name: 'The Center', tint: '#3f8f8b' },
  { id: 'ScorchedEarth_WP', name: 'Scorched Earth', tint: '#c08a45' },
  { id: 'Ragnarok_WP', name: 'Ragnarok', tint: '#5c7fa8' },
  { id: 'Aberration_WP', name: 'Aberration', tint: '#8a5fa3' },
  { id: 'Extinction_WP', name: 'Extinction', tint: '#a85c4c' },
  { id: 'Valguero_WP', name: 'Valguero', tint: '#7d9447' },
  { id: 'Genesis_WP', name: 'Genesis', tint: '#4b78b8' },
  { id: 'Astraeos_WP', name: 'Astraeos', tint: '#b89b52' },
  { id: 'LostColony_WP', name: 'Lost Colony', tint: '#6c8fa0' },
  { id: 'Dragontopia_WP', name: 'Dragontopia', tint: '#a8506b' },
  { id: 'BobsMissions_WP', name: 'Club ARK', tint: '#b0649a', mod: 1005639 },
]
export const mapOf = (id: string) => maps.find((m) => m.id === id) ?? { id, name: id.replace(/_WP$/, ''), tint: '#747d77' }

export const platforms = [
  { id: 'ALL', name: 'Everyone' },
  { id: 'PC', name: 'PC (Steam and Epic)' },
  { id: 'PS5', name: 'PlayStation 5' },
  { id: 'XSX', name: 'Xbox Series X|S' },
  { id: 'WINGDK', name: 'PC (Microsoft Store)' },
]

export const flags: { id: string; name: string; help: string }[] = [
  { id: 'ForceRespawnDinos', name: 'Respawn wild creatures on start', help: 'Replaces every wild creature each time the server starts.' },
  { id: 'ForceAllowCaveFlyers', name: 'Allow flyers in caves', help: 'Lets flying mounts enter caves on maps that normally block them.' },
  { id: 'NoWildBabies', name: 'No wild babies', help: 'Stops baby creatures from spawning in the wild.' },
  { id: 'NoDinos', name: 'No wild creatures', help: 'Stops all wild creatures from spawning.' },
  { id: 'DisableCustomCosmetics', name: 'Block custom cosmetics', help: "Players can't show cosmetic mods on this server." },
  { id: 'AutoDestroyStructures', name: 'Remove decayed structures', help: 'Destroys structures automatically once their decay timer ends.' },
  { id: 'servergamelog', name: 'Write a game log', help: 'Records joins, deaths, tames and admin commands.' },
  { id: 'servergamelogincludetribelogs', name: 'Include tribe logs', help: 'Adds tribe events to the game log.' },
  { id: 'ServerRCONOutputTribeLogs', name: 'Show tribe chat over RCON', help: 'Tribe chat becomes visible to RCON tools.' },
  { id: 'exclusivejoin', name: 'Whitelist only', help: 'Only players on the whitelist in the Admin tab can join.' },
  { id: 'UseServerNetSpeedCheck', name: 'Stricter movement checks', help: 'Discards player movement that arrives too fast.' },
  { id: 'StasisKeepControllers', name: 'Keep creature AI in memory', help: 'Smoother when many creatures load at once, but uses more memory.' },
  { id: 'AlwaysTickDedicatedSkeletalMeshes', name: 'Always animate on the server', help: 'More accurate hits at a high CPU cost.' },
  { id: 'disabledinonetrangescaling', name: 'Full creature network range', help: 'Turns off a network saving that hides distant creatures.' },
  { id: 'UnstasisDinoObstructionCheck', name: 'Fix creatures passing through walls', help: 'Checks for obstacles when creatures load in.' },
  { id: 'disableCharacterTracker', name: 'Disable the character tracker', help: 'Players no longer appear in the character tracker.' },
]

export const commands = [
  'SaveWorld', 'ListPlayers', 'DestroyWildDinos', 'ServerChat ', 'Broadcast ', 'KickPlayer ', 'BanPlayer ', 'UnbanPlayer ',
  'AllowPlayerToJoinNoCheck ', 'DisallowPlayerToJoinNoCheck ', 'SetTimeOfDay 08:00', 'GetGameLog', 'GetChat', 'SetMessageOfTheDay ',
]
