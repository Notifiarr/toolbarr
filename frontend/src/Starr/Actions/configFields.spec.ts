import { describe, expect, it } from 'vitest'
import {
  asBoolean,
  coerceConfig,
  fieldHelpText,
  fieldLabel,
  normalizeChmod,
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

  it('returns season pack upgrade options', () => {
    expect(optionsFor('Sonarr', 'seasonPackUpgrade')?.map(o => o.value)).toEqual([
      'all',
      'threshold',
      'any',
    ])
  })

  it('uses integer colon options outside Radarr', () => {
    expect(optionsFor('Sonarr', 'colonReplacementFormat')?.map(o => o.value)).toContain(5)
    expect(optionsFor('Radarr', 'colonReplacementFormat')?.map(o => o.value)).toContain(
      'smart',
    )
  })

  it('returns directory chmod options with rwx labels', () => {
    expect(optionsFor('Radarr', 'chmodFolder')).toEqual([
      { value: '0700', label: '0700 (rwx------)' },
      { value: '0750', label: '0750 (rwxr-x---)' },
      { value: '0755', label: '0755 (rwxr-xr-x)' },
      { value: '0770', label: '0770 (rwxrwx---)' },
      { value: '0775', label: '0775 (rwxrwxr-x)' },
      { value: '0777', label: '0777 (rwxrwxrwx)' },
    ])
  })

  it('pads a three-digit chmod value to four digits', () => {
    expect(normalizeChmod('755')).toBe('0755')
    expect(normalizeChmod('0755')).toBe('0755')
    expect(
      optionsWithCurrent(optionsFor('Radarr', 'chmodFolder'), '755')?.map(o => o.value),
    ).toEqual(['0700', '0750', '0755', '0770', '0775', '0777'])
    expect(coerceConfig({ chmodFolder: '755' }, { chmodFolder: '755' })).toEqual({
      chmodFolder: '0755',
    })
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

  it('keeps Sonarr media fields added in starr 1.5.2', () => {
    expect(
      orderedKeys('Sonarr', 'MediaManagement', [
        'seasonPackUpgradeThreshold',
        'skipFreeSpaceCheckWhenGrabbing',
        'userRejectedExtensions',
        'seasonPackUpgrade',
      ]),
    ).toEqual([
      'skipFreeSpaceCheckWhenGrabbing',
      'userRejectedExtensions',
      'seasonPackUpgrade',
      'seasonPackUpgradeThreshold',
    ])
    expect(fieldLabel('skipFreeSpaceCheckWhenGrabbing')).toBe(
      'Skip Free Space Check When Grabbing',
    )
  })

  it('keeps Lidarr naming fields added in starr 1.5.2', () => {
    expect(
      orderedKeys('Lidarr', 'Naming', ['numberStyle', 'renameTracks', 'separator']),
    ).toEqual(['renameTracks', 'separator', 'numberStyle'])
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
