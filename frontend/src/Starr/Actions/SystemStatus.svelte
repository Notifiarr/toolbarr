<script lang="ts">
  import { Table, Tooltip } from '@sveltestrap/sveltestrap'
  import { _ } from '/src/libs/Translate.svelte'
  import { fieldLabel } from './configFields'

  let { info = $bindable(), instance = $bindable() } = $props()

  const statusHelp: Record<string, string> = {
    appName: 'The Starr application this instance is running.',
    instanceName: 'The name configured in the application itself.',
    version: 'The installed application version.',
    buildTime: 'When this application build was produced.',
    isDebug: 'Whether the application is running a debug build.',
    isProduction: 'Whether the application is running a production build.',
    isAdmin: 'Whether the process has administrator rights.',
    isUserInteractive: 'Whether the process is attached to an interactive session.',
    startupPath: 'The folder the application started from.',
    appData: 'The folder that holds the application database and config.',
    osName: 'The operating system name reported by the application.',
    osVersion: 'The operating system version reported by the application.',
    isNetCore: 'Whether the application is running on .NET Core.',
    isLinux: 'Whether the application reports a Linux host.',
    isOsx: 'Whether the application reports a macOS host.',
    isWindows: 'Whether the application reports a Windows host.',
    isDocker: 'Whether the application is running inside Docker.',
    isMono: 'Whether the application is running on Mono.',
    isMonoRuntime: 'Whether the current runtime is Mono.',
    mode: 'The current runtime mode, such as console or service.',
    branch: 'The update branch this install follows.',
    authentication: 'The authentication method required by the web UI.',
    sqliteVersion: 'The SQLite library version used by the application.',
    databaseType: 'The database engine, such as SQLite or PostgreSQL.',
    databaseVersion: 'The database server or library version.',
    migrationVersion: 'The database schema migration version.',
    urlBase: 'The URL prefix configured for reverse proxies.',
    runtimeVersion: 'The .NET runtime version.',
    runtimeName: 'The .NET runtime name.',
    packageAuthor: 'The packager or maintainer of this install.',
    packageUpdateMechanism:
      'How this install receives updates, such as Docker or a package manager.',
    packageVersion: 'The package version reported by the installer.',
    startTime: 'When this application process started.',
  }

  let appName = $derived(instance?.App ?? 'app')
  let rows = $derived(
    Object.keys(info ?? {})
      .filter(key => info[key] !== '' && info[key] !== null && info[key] !== undefined)
      .map(key => ({
        key,
        id: 'status-' + appName + '-' + key,
        label: fieldLabel(key),
        help: statusHelp[key] ?? '',
        value: formatValue(info[key]),
      })),
  )

  function formatValue(value: unknown): string {
    if (typeof value == 'boolean') {
      return value ? $_('configvalues.Enabled') : $_('configvalues.Disabled')
    }
    if (typeof value == 'object') return JSON.stringify(value)
    return String(value)
  }
</script>

<p>{$_('instances.SystemStatusHelp')}</p>

<Table bordered responsive size="sm">
  <tbody>
    {#each rows as row (row.key)}
      <tr>
        <th class="nowrap" id={row.id} tabindex={row.help ? 0 : undefined}>
          {row.label}
        </th>
        {#if row.help}
          <Tooltip target={row.id}>{row.help}</Tooltip>
        {/if}
        <td>{row.value}</td>
      </tr>
    {/each}
  </tbody>
</Table>

<style>
  .nowrap {
    white-space: nowrap;
    cursor: help;
  }
</style>
