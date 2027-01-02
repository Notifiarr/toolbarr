export type ConfigOption = { value: string | number; label: string }

const properOptions: ConfigOption[] = [
  { value: 'preferAndUpgrade', label: 'Prefer and Upgrade' },
  { value: 'doNotUpgrade', label: 'Do Not Upgrade Automatically' },
  { value: 'doNotPrefer', label: 'Do Not Prefer' },
]

const rescanOptions: ConfigOption[] = [
  { value: 'always', label: 'Always' },
  { value: 'afterManual', label: 'After Manual' },
  { value: 'never', label: 'Never' },
]

const episodeTitleOptions: ConfigOption[] = [
  { value: 'always', label: 'Always' },
  { value: 'bulkSeasonReleases', label: 'Bulk Season Releases' },
  { value: 'never', label: 'Never' },
]

const fingerprintOptions: ConfigOption[] = [
  { value: 'never', label: 'Never' },
  { value: 'newFiles', label: 'New Files' },
  { value: 'allFiles', label: 'All Files' },
]

const seasonPackUpgradeOptions: ConfigOption[] = [
  { value: 'all', label: 'All' },
  { value: 'threshold', label: 'Threshold' },
  { value: 'any', label: 'Any' },
]

const namingSeparatorOptions: ConfigOption[] = [
  { value: ' ', label: 'Space ( )' },
  { value: '.', label: 'Period (.)' },
  { value: '_', label: 'Underscore (_)' },
  { value: '-', label: 'Dash (-)' },
]

function rwx(bits: number): string {
  return (bits & 4 ? 'r' : '-') + (bits & 2 ? 'w' : '-') + (bits & 1 ? 'x' : '-')
}

function chmodOption(octal: string): ConfigOption {
  const n = Number.parseInt(octal, 8)
  return {
    value: octal,
    label: `${octal} (${rwx((n >> 6) & 7)}${rwx((n >> 3) & 7)}${rwx(n & 7)})`,
  }
}

const chmodFolderOptions: ConfigOption[] = [
  '0700',
  '0750',
  '0755',
  '0770',
  '0775',
  '0777',
].map(chmodOption)

export function normalizeChmod(value: unknown): string {
  const raw = String(value ?? '').trim()
  if (!/^[0-7]{3,4}$/.test(raw)) return raw
  return raw.padStart(4, '0')
}

const radarrColonOptions: ConfigOption[] = [
  { value: 'delete', label: 'Delete' },
  { value: 'dash', label: 'Replace with Dash' },
  { value: 'spaceDash', label: 'Replace with Space Dash' },
  { value: 'spaceDashSpace', label: 'Replace with Space Dash Space' },
  { value: 'smart', label: 'Smart Replace' },
]

const intColonOptions: ConfigOption[] = [
  { value: 0, label: 'Delete' },
  { value: 1, label: 'Replace with Dash' },
  { value: 2, label: 'Replace with Space Dash' },
  { value: 3, label: 'Replace with Space Dash Space' },
  { value: 4, label: 'Smart Replace' },
]

const sonarrColonOptions: ConfigOption[] = [
  ...intColonOptions,
  { value: 5, label: 'Custom' },
]

const multiEpisodeOptions: ConfigOption[] = [
  { value: 0, label: 'Extend' },
  { value: 1, label: 'Duplicate' },
  { value: 2, label: 'Repeat' },
  { value: 3, label: 'Scene' },
  { value: 4, label: 'Range' },
  { value: 5, label: 'Prefixed Range' },
]

const fileDateOptions: Record<string, ConfigOption[]> = {
  Lidarr: [
    { value: 'none', label: 'None' },
    { value: 'albumReleaseDate', label: 'Album Release Date' },
  ],
  Radarr: [
    { value: 'none', label: 'None' },
    { value: 'cinemas', label: 'In Cinemas' },
    { value: 'release', label: 'Physical Release' },
  ],
  Readarr: [
    { value: 'none', label: 'None' },
    { value: 'bookReleaseDate', label: 'Book Release Date' },
  ],
  Sonarr: [
    { value: 'none', label: 'None' },
    { value: 'localAirDate', label: 'Local Air Date' },
    { value: 'utcAirDate', label: 'UTC Air Date' },
  ],
  Whisparr: [
    { value: 'none', label: 'None' },
    { value: 'localAirDate', label: 'Local Air Date' },
    { value: 'utcAirDate', label: 'UTC Air Date' },
  ],
}

const namingOrder: Record<string, string[]> = {
  Lidarr: [
    'renameTracks',
    'replaceIllegalCharacters',
    'colonReplacementFormat',
    'standardTrackFormat',
    'multiDiscTrackFormat',
    'artistFolderFormat',
    'includeArtistName',
    'includeAlbumTitle',
    'includeQuality',
    'replaceSpaces',
    'separator',
    'numberStyle',
  ],
  Radarr: [
    'renameMovies',
    'replaceIllegalCharacters',
    'colonReplacementFormat',
    'standardMovieFormat',
    'movieFolderFormat',
  ],
  Readarr: [
    'renameBooks',
    'replaceIllegalCharacters',
    'colonReplacementFormat',
    'standardBookFormat',
    'authorFolderFormat',
    'includeAuthorName',
    'includeBookTitle',
    'includeQuality',
    'replaceSpaces',
    'separator',
    'numberStyle',
  ],
  Sonarr: [
    'renameEpisodes',
    'replaceIllegalCharacters',
    'colonReplacementFormat',
    'customColonReplacementFormat',
    'multiEpisodeStyle',
    'standardEpisodeFormat',
    'dailyEpisodeFormat',
    'animeEpisodeFormat',
    'seriesFolderFormat',
    'seasonFolderFormat',
    'specialsFolderFormat',
  ],
}
namingOrder.Whisparr = namingOrder.Sonarr

const mediaOrder: Record<string, string[]> = {
  Lidarr: [
    'autoUnmonitorPreviouslyDownloadedTracks',
    'recycleBin',
    'recycleBinCleanupDays',
    'downloadPropersAndRepacks',
    'createEmptyArtistFolders',
    'deleteEmptyFolders',
    'fileDate',
    'watchLibraryForChanges',
    'rescanAfterRefresh',
    'allowFingerprinting',
    'skipFreeSpaceCheckWhenImporting',
    'minimumFreeSpaceWhenImporting',
    'copyUsingHardlinks',
    'importExtraFiles',
    'extraFileExtensions',
    'enableMediaInfo',
    'setPermissionsLinux',
    'chmodFolder',
    'chownGroup',
    'useScriptImport',
    'scriptImportPath',
  ],
  Radarr: [
    'autoUnmonitorPreviouslyDownloadedMovies',
    'recycleBin',
    'recycleBinCleanupDays',
    'downloadPropersAndRepacks',
    'createEmptyMovieFolders',
    'deleteEmptyFolders',
    'fileDate',
    'rescanAfterRefresh',
    'autoRenameFolders',
    'skipFreeSpaceCheckWhenImporting',
    'minimumFreeSpaceWhenImporting',
    'copyUsingHardlinks',
    'importExtraFiles',
    'extraFileExtensions',
    'enableMediaInfo',
    'setPermissionsLinux',
    'chmodFolder',
    'chownGroup',
    'useScriptImport',
    'scriptImportPath',
  ],
  Readarr: [
    'autoUnmonitorPreviouslyDownloadedBooks',
    'recycleBin',
    'recycleBinCleanupDays',
    'downloadPropersAndRepacks',
    'createEmptyAuthorFolders',
    'deleteEmptyFolders',
    'fileDate',
    'watchLibraryForChanges',
    'rescanAfterRefresh',
    'allowFingerprinting',
    'skipFreeSpaceCheckWhenImporting',
    'minimumFreeSpaceWhenImporting',
    'copyUsingHardlinks',
    'importExtraFiles',
    'extraFileExtensions',
    'setPermissionsLinux',
    'chmodFolder',
    'chownGroup',
  ],
  Sonarr: [
    'autoUnmonitorPreviouslyDownloadedEpisodes',
    'recycleBin',
    'recycleBinCleanupDays',
    'downloadPropersAndRepacks',
    'episodeTitleRequired',
    'createEmptySeriesFolders',
    'deleteEmptyFolders',
    'fileDate',
    'rescanAfterRefresh',
    'skipFreeSpaceCheckWhenGrabbing',
    'skipFreeSpaceCheckWhenImporting',
    'minimumFreeSpaceWhenImporting',
    'copyUsingHardlinks',
    'importExtraFiles',
    'extraFileExtensions',
    'userRejectedExtensions',
    'seasonPackUpgrade',
    'seasonPackUpgradeThreshold',
    'enableMediaInfo',
    'setPermissionsLinux',
    'chmodFolder',
    'chownGroup',
    'useScriptImport',
    'scriptImportPath',
  ],
}
mediaOrder.Whisparr = mediaOrder.Sonarr

export function orderedKeys(app: string, tab: string, keys: string[]): string[] {
  const preferred = (tab == 'Naming' ? namingOrder : mediaOrder)[app] ?? []
  const remaining = new Set(keys)
  const ordered: string[] = []

  for (const key of preferred) {
    if (!remaining.has(key)) continue
    ordered.push(key)
    remaining.delete(key)
  }

  return ordered.concat([...remaining].filter(key => key != 'pathsDefaultStatic'))
}

export function cloneConfig(info: unknown): Record<string, any> {
  if (!info || typeof info != 'object' || Array.isArray(info)) return {}
  return JSON.parse(JSON.stringify(info))
}

const fieldLabels: Record<string, string> = {
  renameMovies: 'Rename Movies',
  renameEpisodes: 'Rename Episodes',
  renameTracks: 'Rename Tracks',
  renameBooks: 'Rename Books',
  replaceIllegalCharacters: 'Replace Illegal Characters',
  colonReplacementFormat: 'Colon Replacement',
  customColonReplacementFormat: 'Custom Colon Replacement',
  multiEpisodeStyle: 'Multi-Episode Style',
  standardMovieFormat: 'Standard Movie Format',
  movieFolderFormat: 'Movie Folder Format',
  standardEpisodeFormat: 'Standard Episode Format',
  dailyEpisodeFormat: 'Daily Episode Format',
  animeEpisodeFormat: 'Anime Episode Format',
  seriesFolderFormat: 'Series Folder Format',
  seasonFolderFormat: 'Season Folder Format',
  specialsFolderFormat: 'Specials Folder Format',
  standardTrackFormat: 'Standard Track Format',
  multiDiscTrackFormat: 'Multi-Disc Track Format',
  artistFolderFormat: 'Artist Folder Format',
  standardBookFormat: 'Standard Book Format',
  authorFolderFormat: 'Author Folder Format',
  includeArtistName: 'Include Artist Name',
  includeAlbumTitle: 'Include Album Title',
  includeAuthorName: 'Include Author Name',
  includeBookTitle: 'Include Book Title',
  includeQuality: 'Include Quality',
  replaceSpaces: 'Replace Spaces',
  separator: 'Separator',
  numberStyle: 'Number Style',
  autoUnmonitorPreviouslyDownloadedMovies: 'Unmonitor Deleted Movies',
  autoUnmonitorPreviouslyDownloadedEpisodes: 'Unmonitor Deleted Episodes',
  autoUnmonitorPreviouslyDownloadedTracks: 'Unmonitor Deleted Tracks',
  autoUnmonitorPreviouslyDownloadedBooks: 'Unmonitor Deleted Books',
  recycleBin: 'Recycle Bin Path',
  recycleBinCleanupDays: 'Recycle Bin Cleanup Days',
  downloadPropersAndRepacks: 'Propers and Repacks',
  createEmptyMovieFolders: 'Create Empty Movie Folders',
  createEmptySeriesFolders: 'Create Empty Series Folders',
  createEmptyArtistFolders: 'Create Empty Artist Folders',
  createEmptyAuthorFolders: 'Create Empty Author Folders',
  deleteEmptyFolders: 'Delete Empty Folders',
  fileDate: 'File Date',
  rescanAfterRefresh: 'Rescan After Refresh',
  autoRenameFolders: 'Auto Rename Folders',
  skipFreeSpaceCheckWhenGrabbing: 'Skip Free Space Check When Grabbing',
  skipFreeSpaceCheckWhenImporting: 'Skip Free Space Check When Importing',
  minimumFreeSpaceWhenImporting: 'Minimum Free Space (MB)',
  copyUsingHardlinks: 'Use Hardlinks instead of Copy',
  importExtraFiles: 'Import Extra Files',
  extraFileExtensions: 'Extra File Extensions',
  userRejectedExtensions: 'Additional Rejected File Extensions',
  seasonPackUpgrade: 'Allow Season Pack Upgrades',
  seasonPackUpgradeThreshold: 'Season Pack Upgrade Threshold (%)',
  enableMediaInfo: 'Analyze Video Files',
  setPermissionsLinux: 'Set Permissions',
  chmodFolder: 'chmod Folder',
  chownGroup: 'chown Group',
  useScriptImport: 'Use Script Import',
  scriptImportPath: 'Script Import Path',
  watchLibraryForChanges: 'Watch Library for Changes',
  allowFingerprinting: 'Audio Fingerprinting',
  episodeTitleRequired: 'Episode Title Required',
}

const fieldHelp: Record<string, string> = {
  renameMovies:
    'When enabled, movie files are renamed to the standard movie format. When disabled, existing file names stay as they are.',
  renameEpisodes:
    'When enabled, episode files are renamed to the selected formats. When disabled, existing file names stay as they are.',
  renameTracks:
    'When enabled, track files are renamed to the selected formats. When disabled, existing file names stay as they are.',
  renameBooks:
    'When enabled, book files are renamed to the selected formats. When disabled, existing file names stay as they are.',
  replaceIllegalCharacters:
    'When enabled, illegal characters are replaced. When disabled, they are removed.',
  colonReplacementFormat:
    'Choose how a colon in a title is rewritten in file and folder names.',
  customColonReplacementFormat:
    'Used only when Colon Replacement is Custom. Enter the text that should replace a colon.',
  multiEpisodeStyle: 'Choose how a file that covers more than one episode is named.',
  standardMovieFormat:
    'Tokens such as {Movie Title} and {Release Year} control the movie file name.',
  movieFolderFormat: 'Tokens control the folder name created for each movie.',
  standardEpisodeFormat: 'Tokens control the file name for standard episodes.',
  dailyEpisodeFormat: 'Tokens control the file name for daily episodes.',
  animeEpisodeFormat: 'Tokens control the file name for anime episodes.',
  seriesFolderFormat: 'Tokens control the folder name created for each series.',
  seasonFolderFormat: 'Tokens control the folder name created for each season.',
  specialsFolderFormat: 'Tokens control the folder name created for specials.',
  standardTrackFormat: 'Tokens control the file name for a standard track.',
  multiDiscTrackFormat: 'Tokens control the file name for a track on a multi-disc album.',
  artistFolderFormat: 'Tokens control the folder name created for each artist.',
  standardBookFormat: 'Tokens control the file name for a book.',
  authorFolderFormat: 'Tokens control the folder name created for each author.',
  includeArtistName: 'When enabled, the artist name is included in the track file name.',
  includeAlbumTitle: 'When enabled, the album title is included in the track file name.',
  includeAuthorName: 'When enabled, the author name is included in the book file name.',
  includeBookTitle: 'When enabled, the book title is included in the book file name.',
  includeQuality: 'When enabled, the quality name is included in the file name.',
  replaceSpaces: 'When enabled, spaces in file names are replaced.',
  separator: 'Character used between naming tokens when the app builds a file name.',
  numberStyle: 'Number format used in generated file names.',
  autoUnmonitorPreviouslyDownloadedMovies:
    'When enabled, movies deleted from disk are unmonitored so they are not downloaded again.',
  autoUnmonitorPreviouslyDownloadedEpisodes:
    'When enabled, episodes deleted from disk are unmonitored so they are not downloaded again.',
  autoUnmonitorPreviouslyDownloadedTracks:
    'When enabled, tracks deleted from disk are unmonitored so they are not downloaded again.',
  autoUnmonitorPreviouslyDownloadedBooks:
    'When enabled, books deleted from disk are unmonitored so they are not downloaded again.',
  recycleBin:
    'Deleted or upgraded files go here instead of being removed immediately. Leave empty to delete at once.',
  recycleBinCleanupDays:
    'Files older than this many days are removed from the recycle bin. Use 0 to keep them until you empty it.',
  downloadPropersAndRepacks:
    'Prefer and Upgrade ranks propers and repacks higher and treats them as upgrades. Do Not Prefer uses custom format scores instead.',
  createEmptyMovieFolders:
    'When enabled, missing movie folders are created during a disk scan.',
  createEmptySeriesFolders:
    'When enabled, missing series folders are created during a disk scan.',
  createEmptyArtistFolders:
    'When enabled, missing artist folders are created during a disk scan.',
  createEmptyAuthorFolders:
    'When enabled, missing author folders are created during a disk scan.',
  deleteEmptyFolders:
    'When enabled, empty folders are deleted during a disk scan and when files are deleted.',
  fileDate: 'Choose which date is written to imported files.',
  rescanAfterRefresh:
    'Always rescans after every refresh. After Manual rescans only after a manual refresh. Never skips the rescan.',
  autoRenameFolders:
    'When enabled, movie folders are renamed when the movie is refreshed or renamed.',
  skipFreeSpaceCheckWhenGrabbing:
    'Skip checking the root folder for enough free space for the release size before grabbing.',
  skipFreeSpaceCheckWhenImporting:
    'Use this when the app cannot detect free space on the root folder.',
  minimumFreeSpaceWhenImporting:
    'Imports stop when free space would drop below this many megabytes.',
  copyUsingHardlinks:
    'Hardlinks import a seeding torrent without using extra disk space. They work only when the source and destination are on the same volume.',
  importExtraFiles:
    'When enabled, matching extra files such as subtitles and nfo files are imported with the media file.',
  extraFileExtensions:
    'Comma-separated extra file extensions to import, for example sub,srt,nfo.',
  userRejectedExtensions:
    'Comma-separated file extensions that fail a download. Fail Downloads also needs to be enabled on the indexer.',
  seasonPackUpgrade:
    'All requires a season pack to upgrade every episode. Threshold requires an upgrade for at least the given percent of episodes. Any allows a pack that upgrades any episode.',
  seasonPackUpgradeThreshold:
    'Used when Allow Season Pack Upgrades is Threshold. Require a season pack to upgrade at least this percent of episodes.',
  enableMediaInfo:
    'When enabled, the app reads resolution, runtime, and codec details from files. This can cause high disk or network activity during scans.',
  setPermissionsLinux:
    'When enabled, chmod runs when files are imported or renamed. This does not work on Windows.',
  chmodFolder: 'Unix permission applied to folders, for example 0755.',
  chownGroup:
    'Group name or gid used when setting folder ownership. Leave empty to skip.',
  useScriptImport:
    'When enabled, imports run through a script, for example to transcode files.',
  scriptImportPath: 'Path to the import script used when script import is enabled.',
  watchLibraryForChanges:
    'When enabled, the app watches library folders and rescans when files change.',
  allowFingerprinting:
    'Choose when audio fingerprinting runs. Fingerprinting can identify tracks, and it uses more CPU.',
  episodeTitleRequired:
    'Always requires an episode title before import. Bulk Season Releases requires titles only for season packs. Never imports files without titles.',
  includeCustomFormatWhenRenaming:
    'When enabled, this format name can be inserted into renamed files with the Custom Formats naming token.',
}

export function fieldLabel(key: string): string {
  if (fieldLabels[key]) return fieldLabels[key]
  return key
    .replace(/([A-Z])/g, ' $1')
    .replace(/^./, letter => letter.toUpperCase())
    .trim()
}

export function fieldHelpText(key: string): string {
  return fieldHelp[key] ?? ''
}

export function asBoolean(value: unknown): boolean {
  return value === true || value === 'true' || value === 1 || value === '1'
}

export function optionsFor(app: string, key: string): ConfigOption[] | undefined {
  switch (key) {
    case 'downloadPropersAndRepacks':
      return properOptions
    case 'rescanAfterRefresh':
      return rescanOptions
    case 'episodeTitleRequired':
      return episodeTitleOptions
    case 'allowFingerprinting':
      return fingerprintOptions
    case 'seasonPackUpgrade':
      return seasonPackUpgradeOptions
    case 'separator':
      return namingSeparatorOptions
    case 'fileDate':
      return fileDateOptions[app]
    case 'chmodFolder':
      return chmodFolderOptions
    case 'colonReplacementFormat':
      if (app == 'Radarr') return radarrColonOptions
      if (app == 'Sonarr' || app == 'Whisparr') return sonarrColonOptions
      return intColonOptions
    case 'multiEpisodeStyle':
      return multiEpisodeOptions
    default:
      return undefined
  }
}

export function optionsWithCurrent(
  options: ConfigOption[] | undefined,
  value: unknown,
): ConfigOption[] | undefined {
  if (!options) return undefined
  const current =
    options === chmodFolderOptions ? normalizeChmod(value) : (value as string | number)
  if (options.some(option => option.value == current)) return options
  return [...options, { value: current, label: String(value) }]
}

export function coerceConfig(
  form: Record<string, any>,
  original: Record<string, any>,
): Record<string, any> {
  const out = { ...form }
  for (const [key, value] of Object.entries(original)) {
    if (typeof value == 'number') out[key] = Number(out[key])
    if (typeof value == 'boolean') out[key] = asBoolean(out[key])
  }
  if (out.chmodFolder != undefined && out.chmodFolder != '') {
    out.chmodFolder = normalizeChmod(out.chmodFolder)
  }
  return out
}
