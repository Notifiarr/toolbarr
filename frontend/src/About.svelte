<script lang="ts">
  import Fa from 'svelte-fa'
  import { faGear, faCode } from '@fortawesome/free-solid-svg-icons'
  import { faSvelte } from '@fortawesome/free-brands-svg-icons'
  import { EventsOn, EventsOff } from '/wailsjs/runtime'
  import {
    CheckUpdate,
    DownloadUpdate,
    LaunchInstaller,
    OpenFolder,
  } from '/wailsjs/go/app/App'
  import {
    Container,
    Row,
    Table,
    Col,
    Card,
    CardBody,
    CardTitle,
    Tooltip,
    Button,
    Progress,
    Badge,
  } from '@sveltestrap/sveltestrap'
  import BGLogo from '/src/libs/BackgroundLogo.svelte'
  import { app, conf } from '/src/libs/config'
  import { toast, onOnce, onInterval } from '/src/libs/funcs'
  import T, { _ } from '/src/libs/Translate.svelte'
  import githubIcon from '/src/assets/images/github.svg'
  import discordIcon from '/src/assets/images/discord.svg'
  import notifiarrIcon from '/src/assets/images/notifiarr.svg'
  import goliftIcon from '/src/assets/images/golift.png'
  import servarrIcon from '/src/assets/images/servarr.png'
  let { hidden = $bindable(false) } = $props()

  let update = $state({ Downloading: '', Checked: false, Failed: '', Downloaded: '' })

  let release = $state({ Outdate: false, FilePath: '', Current: '', Size: '' })

  let progress = $state(0.0)
  let msg = $state($_('aboutPage.justWaitin'))
  let timer = $state(0)

  let links = $derived([
    {
      href: 'https://github.com/Notifiarr/toolbarr',
      icon: githubIcon,
      label: `${$app.Title || 'Toolbarr'} GitHub`,
      mono: true,
    },
    {
      href: 'https://notifiarr.com/discord',
      icon: discordIcon,
      label: 'Notifiarr Discord',
    },
    { href: 'https://golift.io/discord', icon: discordIcon, label: 'Go Lift Discord' },
    { href: 'https://notifiarr.com', icon: notifiarrIcon, label: 'Notifiarr' },
    { href: 'https://golift.io', icon: goliftIcon, label: 'Go Lift' },
    { href: 'https://wiki.servarr.com', icon: servarrIcon, label: 'Servarr Wiki' },
    { href: 'https://svelte.dev', fa: faSvelte, faColor: '#ff3e00', label: 'Svelte' },
    { href: 'https://wails.io', fa: faCode, label: 'Wails' },
  ])

  function checkUpdate(e: MouseEvent) {
    e.preventDefault()
    update.Downloading = $_('aboutPage.Checkingforupdate')

    CheckUpdate().then(
      result => {
        release = result
        update.Checked = true
        update.Downloading = ''
        msg = $_('aboutPage.Thatwascool')
        if (release.Outdate)
          msg = $app.IsLinux
            ? $_('aboutPage.Useyourpackagemanager')
            : $_('aboutPage.UpdateAvailable') +
              ' ' +
              $_('aboutPage.Clickthebuttontouseit')
      },
      error => {
        update.Failed = $_('aboutPage.Errorchecking')
        toast('error', error)
        update.Downloading = ''
      },
    )
  }

  function installUpdate(e: MouseEvent) {
    e.preventDefault()
    update.Downloading = $_('aboutPage.Launchinginstaller')
    LaunchInstaller(release.FilePath).then(result => {
      update.Downloading = result
    })
  }

  function openFolder(e: MouseEvent) {
    e.preventDefault()
    OpenFolder(release.FilePath).then(msg => toast('info', msg))
  }

  function downloadUpdate(e: MouseEvent) {
    e.preventDefault()
    update.Downloading = $_('aboutPage.Downloadingtheupdate')

    DownloadUpdate().then(
      data => {
        update.Checked = true
        release.FilePath = data.Path
        toast('info', $_('words.Downloading') + ': ' + data.Path)
        EventsOn('downloadProgress', data => (progress = data))
        EventsOn('downloadFinished', () => {
          EventsOff('downloadProgress', 'downloadFinished')
          update.Downloaded = 'Open ' + ($app.IsMac ? 'DMG' : $_('words.Installer'))
          update.Downloading = ''
          msg =
            ($app.IsMac
              ? $_('aboutPage.Diskimagedownloaded')
              : $_('aboutPage.Installerdownloaded')) +
            ' ' +
            $_('aboutPage.Clickabuttontouseit')
          onOnce(() => (progress = 0.0), 0.5)
        })
      },
      error => {
        update.Failed = $_('aboutPage.Errordownloading')
        toast('error', error)
        update.Downloading = ''
      },
    )
  }

  $effect(() => {
    timer = new Date().getTime() / 1000 - ($app.StartTime ? $app.StartTime : 0)
  })
  onInterval(() => {
    timer = new Date().getTime() / 1000 - ($app.StartTime ? $app.StartTime : 0)
  }, 1)
  /* All of this is to create a "running" timer. */
  let days = $derived(Math.floor(timer / 86400))
  let hours = $derived(Math.floor((timer - days * 86400) / 3600))
  let minutes = $derived(Math.floor((timer - days * 86400 - hours * 3600) / 60))
  let seconds = $derived(Math.floor(timer - days * 86400 - hours * 3600 - minutes * 60))
  let uptime = $derived(
    (days > 0 ? days + 'd ' : '') +
      (hours > 0 ? hours + 'h ' : '') +
      (minutes > 0 ? minutes + 'm ' : '') +
      (seconds > 0 ? seconds + 's ' : ''),
  )
</script>

<BGLogo {hidden} url="golift">
  <Container fluid>
    <div class="about">
      <div class="about-hero">
        <h1>{$_('words.About')} {$app.Title}</h1>
        <p>{$_('aboutPage.toolbarDescription')}</p>
        <p>
          <T
            id="aboutPage.NeedHelp"
            githubURL="https://github.com/Notifiarr/toolbarr/issues/new/choose"
            discordURL="https://notifiarr.com/discord" />
        </p>
      </div>

      <Row class="g-3">
        {#if Object.keys($app).length > 0}
          <Col md="6">
            <Card color={$conf.Dark ? 'secondary' : 'light'}>
              <CardBody>
                <CardTitle>{$_('aboutPage.AppInfo')}</CardTitle>
                <Table borderless class="about-table mb-2">
                  <tbody>
                    <tr>
                      <th>{$_('words.Version')}</th>
                      <td>v{$app.Version}-{$app.Revision} ({$app.GoVersion})</td>
                    </tr>
                    <tr>
                      <th>{$_('words.Branch')}</th>
                      <td>{$app.Branch}</td>
                    </tr>
                    <tr>
                      <th>{$_('words.Created')}</th>
                      <td>
                        {$app.BuildDate}
                        {$_('words.by')}
                        {$app.BuildUser}
                      </td>
                    </tr>
                    <tr>
                      <th>
                        <span id="runningTime">{$_('words.Running')}</span>
                        <Tooltip target="runningTime" placement="top">
                          {$_('aboutPage.RunningSince')}:<br />{$app.Started}
                        </Tooltip>
                      </th>
                      <td>{uptime}</td>
                    </tr>
                  </tbody>
                </Table>
                {#if update.Failed}
                  <Button block disabled size="sm" color="danger">{update.Failed}</Button>
                {:else if update.Downloading}
                  <Button block disabled size="sm" color="danger">
                    {update.Downloading}
                    <Fa spin primaryColor="yellow" icon={faGear} />
                  </Button>
                {:else if update.Downloaded}
                  <Tooltip target="installButton">{release.FilePath}</Tooltip>
                  <Tooltip target="folderButton">
                    {release.FilePath.split(/[\\/]/)
                      .slice(0, -1)
                      .join($app.IsWindows ? '\\' : '/')}
                  </Tooltip>
                  <Button
                    id="installButton"
                    style="width:49%"
                    outline
                    onclick={installUpdate}
                    size="sm"
                    color="primary">
                    {update.Downloaded}
                  </Button>
                  <Button
                    id="folderButton"
                    style="width:49%"
                    outline
                    onclick={openFolder}
                    size="sm"
                    color="info">
                    {$_('aboutPage.OpenFolder')}
                  </Button>
                {:else if release.Outdate}
                  {#if $app.IsLinux}
                    <Button block outline disabled size="sm" color="warning">
                      {$_('aboutPage.UpdateAvailable')} v{release.Current}
                    </Button>
                  {:else}
                    <Button
                      block
                      outline
                      onclick={downloadUpdate}
                      size="sm"
                      color="warning">
                      {$_('words.Download')}: v{release.Current} ({release.Size})
                    </Button>
                  {/if}
                {:else if update.Checked}
                  <Button block color="success" disabled size="sm">
                    {$_('aboutPage.Up-to-date')}
                    {$_('words.Current')}: v{release.Current}
                  </Button>
                {:else}
                  <Button block outline size="sm" color="info" onclick={checkUpdate}>
                    {$_('aboutPage.Checkforupdate')}
                  </Button>
                {/if}
                {#if progress}
                  <Progress
                    class="mt-2"
                    striped
                    animated
                    color="success"
                    value={progress * 100}>
                    {(progress * 100).toFixed(0)}%
                  </Progress>
                {:else}
                  <div class="mt-2">
                    <Badge class="about-badge" color="dark">{msg}</Badge>
                  </div>
                {/if}
              </CardBody>
            </Card>
          </Col>
        {/if}

        <Col md="6">
          <Card color={$conf.Dark ? 'secondary' : 'light'}>
            <CardBody>
              <CardTitle>{$_('words.Development')}</CardTitle>
              <div class="link-grid">
                {#each links as link (link.href)}
                  <div class="link-row">
                    {#if link.fa}
                      <span class="link-ico link-fa">
                        <Fa icon={link.fa} primaryColor={link.faColor} />
                      </span>
                    {:else}
                      <img
                        src={link.icon}
                        alt=""
                        class={{ 'link-ico': true, 'link-ico-mono': link.mono }} />
                    {/if}
                    <span class="link-copy">
                      <open-browser href={link.href}>{link.label}</open-browser>
                      <small class="hint">{link.href.replace('https://', '')}</small>
                    </span>
                  </div>
                {/each}
              </div>
            </CardBody>
          </Card>
        </Col>
      </Row>
    </div>
  </Container>
</BGLogo>

<style>
  .about {
    text-align: left;
    padding: 0 0.5rem 1.5rem;
  }

  .about-hero {
    margin-bottom: 1rem;
  }

  .about-hero h1 {
    margin-bottom: 0.15rem;
  }

  .about-hero p {
    margin-bottom: 0.35rem;
  }

  .about-hero p:last-child {
    margin-bottom: 0;
  }

  .about :global(.about-table) {
    width: 100%;
  }

  .about :global(.about-table th) {
    width: 7.5rem;
    color: var(--bs-secondary-color, #6c757d);
    font-weight: 600;
  }

  .about :global(.about-table th),
  .about :global(.about-table td) {
    padding-block: 0.3rem;
  }

  .link-grid {
    display: grid;
    grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
    column-gap: 1rem;
    row-gap: 0.55rem;
  }

  .link-row {
    display: flex;
    align-items: flex-start;
    gap: 0.6rem;
    min-width: 0;
    line-height: 1.25;
  }

  .link-copy {
    min-width: 0;
  }

  .hint {
    display: block;
    opacity: 0.75;
  }

  .link-ico {
    width: 1.75rem;
    height: 1.75rem;
    object-fit: contain;
    flex-shrink: 0;
  }

  .link-fa {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    font-size: 1.45rem;
  }

  :global(body.dark-mode) .link-ico-mono {
    filter: invert(1);
  }

  :global(.about-badge) {
    --bs-bg-opacity: 0.5 !important;
  }
</style>
