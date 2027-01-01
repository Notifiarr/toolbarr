import { describe, expect, it } from 'vitest'
import {
  asBoolean,
  coerceConfig,
  fieldHelpText,
  fieldLabel,
  optionsFor,
  optionsWithCurrent,
  orderedKeys,
} from './configFields'

describe('configFields', () => {
  it('labels known settings with readable names', () => {
    expect(fieldLabel('downloadPropersAndRepacks')).toBe('Propers and Repacks')
    expect(fieldLabel('someUnknownKey')).toBe('Some Unknown Key')
  })

  it('returns help for naming and media settings', () => {
    expect(fieldHelpText('renameMovies')).toContain(
      'renamed to the standard movie format',
    )
    expect(fieldHelpText('createEmptyMovieFolders')).toContain('disk scan')
    expect(fieldHelpText('unknown')).toBe('')
  })

  it('treats select strings as booleans', () => {
    expect(asBoolean('false')).toBe(false)
    expect(asBoolean('true')).toBe(true)
    expect(asBoolean(false)).toBe(false)
  })

  it('returns proper download options', () => {
    expect(optionsFor('Radarr', 'downloadPropersAndRepacks')?.map(o => o.value)).toEqual([
      'preferAndUpgrade',
      'doNotUpgrade',
      'doNotPrefer',
    ])
  })

  it('uses integer colon options outside Radarr', () => {
    expect(optionsFor('Sonarr', 'colonReplacementFormat')?.map(o => o.value)).toContain(5)
    expect(optionsFor('Radarr', 'colonReplacementFormat')?.map(o => o.value)).toContain(
      'smart',
    )
  })

  it('keeps an unknown current value in the select', () => {
    const options = optionsWithCurrent(optionsFor('Radarr', 'fileDate'), 'future')
    expect(options?.at(-1)).toEqual({ value: 'future', label: 'future' })
  })

  it('keeps naming fields in Starr order', () => {
    expect(
      orderedKeys('Radarr', 'Naming', [
        'standardMovieFormat',
        'renameMovies',
        'movieFolderFormat',
      ]),
    ).toEqual(['renameMovies', 'standardMovieFormat', 'movieFolderFormat'])
  })

  it('hides the internal pathsDefaultStatic field', () => {
    expect(
      orderedKeys('Radarr', 'MediaManagement', [
        'recycleBin',
        'pathsDefaultStatic',
        'fileDate',
      ]),
    ).toEqual(['recycleBin', 'fileDate'])
  })

  it('coerces select strings back to numbers and booleans', () => {
    expect(
      coerceConfig(
        { id: '1', renameMovies: 1, recycleBinCleanupDays: '7' },
        { id: 1, renameMovies: true, recycleBinCleanupDays: 7 },
      ),
    ).toEqual({ id: 1, renameMovies: true, recycleBinCleanupDays: 7 })
  })

  it('does not treat the string false as enabled', () => {
    expect(coerceConfig({ renameMovies: 'false' }, { renameMovies: true })).toEqual({
      renameMovies: false,
    })
  })
})
