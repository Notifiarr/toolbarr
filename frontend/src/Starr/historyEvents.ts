import {
  faBan,
  faCircleQuestion,
  faCircleXmark,
  faDownload,
  faFileImport,
  faKey,
  faMagnifyingGlass,
  faPen,
  faRss,
  faTags,
  faTrash,
  faTriangleExclamation,
} from '@fortawesome/free-solid-svg-icons'

const icons: Record<string, typeof faDownload> = {
  grabbed: faDownload,
  releaseGrabbed: faDownload,
  downloadFolderImported: faFileImport,
  seriesFolderImported: faFileImport,
  movieFolderImported: faFileImport,
  artistFolderImported: faFileImport,
  trackFileImported: faFileImport,
  bookFileImported: faFileImport,
  downloadImported: faFileImport,
  downloadFailed: faCircleXmark,
  movieFileDeleted: faTrash,
  episodeFileDeleted: faTrash,
  trackFileDeleted: faTrash,
  bookFileDeleted: faTrash,
  movieFileRenamed: faPen,
  episodeFileRenamed: faPen,
  trackFileRenamed: faPen,
  bookFileRenamed: faPen,
  downloadIgnored: faBan,
  albumImportIncomplete: faTriangleExclamation,
  bookImportIncomplete: faTriangleExclamation,
  trackFileRetagged: faTags,
  bookFileRetagged: faTags,
  indexerQuery: faMagnifyingGlass,
  indexerRss: faRss,
  indexerAuth: faKey,
  indexerInfo: faCircleQuestion,
  unknown: faCircleQuestion,
}

export function historyEventIcon(eventType: string | undefined): typeof faDownload {
  if (!eventType) return faCircleQuestion
  return icons[eventType] ?? faCircleQuestion
}
