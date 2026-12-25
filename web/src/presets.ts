import type { Boost } from './api'

/** A named group of settings. Values are filled in on the Game settings page, where they can be checked before saving. */
export type Preset = { id: string; name: string; about: string; set: Record<string, string> }

export const presets: Preset[] = [
  {
    id: 'relaxed',
    name: 'Relaxed PvE',
    about: 'Friendly play with quicker taming and breeding, no decay and longer days. Good for friends who play a few evenings a week.',
    set: {
      ServerPVE: 'True', OverrideOfficialDifficulty: '5', DifficultyOffset: '1',
      XPMultiplier: '2', HarvestAmountMultiplier: '3', TamingSpeedMultiplier: '5',
      PlayerCharacterFoodDrainMultiplier: '0.7', PlayerCharacterWaterDrainMultiplier: '0.7',
      DayTimeSpeedScale: '0.7', NightTimeSpeedScale: '1.5',
      MatingIntervalMultiplier: '0.3', EggHatchSpeedMultiplier: '10', BabyMatureSpeedMultiplier: '15', BabyCuddleIntervalMultiplier: '0.1', BabyImprintAmountMultiplier: '3',
      AllowFlyerCarryPvE: 'True', DisableStructureDecayPvE: 'True', DisableDinoDecayPvE: 'True', AlwaysAllowStructurePickup: 'True',
      DisableCryopodFridgeRequirement: 'True',
    },
  },
  {
    id: 'solo',
    name: 'Solo or a couple of players',
    about: 'Everything is quicker, so one or two people can tame, breed and build without a tribe.',
    set: {
      ServerPVE: 'True', OverrideOfficialDifficulty: '5', DifficultyOffset: '1',
      XPMultiplier: '4', HarvestAmountMultiplier: '5', TamingSpeedMultiplier: '10',
      PlayerCharacterFoodDrainMultiplier: '0.5', PlayerCharacterWaterDrainMultiplier: '0.5', PlayerCharacterStaminaDrainMultiplier: '0.7', PlayerResistanceMultiplier: '0.7',
      DayTimeSpeedScale: '0.7', NightTimeSpeedScale: '2',
      MatingIntervalMultiplier: '0.1', EggHatchSpeedMultiplier: '25', BabyMatureSpeedMultiplier: '40', BabyCuddleIntervalMultiplier: '0.04', BabyImprintAmountMultiplier: '8',
      AllowFlyerCarryPvE: 'True', DisableStructureDecayPvE: 'True', DisableDinoDecayPvE: 'True', AlwaysAllowStructurePickup: 'True',
      DisableCryopodFridgeRequirement: 'True',
    },
  },
  {
    id: 'pvp',
    name: 'Fast PvP',
    about: 'Quick gathering and breeding to get back into the fight, with offline raid protection.',
    set: {
      ServerPVE: 'False', OverrideOfficialDifficulty: '5', DifficultyOffset: '1',
      XPMultiplier: '5', HarvestAmountMultiplier: '5', TamingSpeedMultiplier: '10',
      MatingIntervalMultiplier: '0.1', EggHatchSpeedMultiplier: '25', BabyMatureSpeedMultiplier: '30', BabyCuddleIntervalMultiplier: '0.05', BabyImprintAmountMultiplier: '6',
      PreventOfflinePvP: 'True', PreventOfflinePvPInterval: '900', bDisableFriendlyFire: 'True',
    },
  },
]

/** Clears everything the setups above touch, so the game's own values apply. */
export const standard: Preset = {
  id: 'standard',
  name: 'Standard ARK',
  about: "Puts everything the other setups change back to the game's own values. Other settings stay as they are.",
  set: {},
}
export const presetKeys = [...new Set(presets.flatMap((p) => Object.keys(p.set)))]

export const weekendBoost: Boost = {
  id: '',
  enabled: true,
  startDay: 5,
  startTime: '18:00',
  endDay: 0,
  endTime: '23:00',
  rates: { XPMultiplier: 2, HarvestAmountMultiplier: 2, TamingSpeedMultiplier: 2, BabyMatureSpeedMultiplier: 2, EggHatchSpeedMultiplier: 2 },
}
