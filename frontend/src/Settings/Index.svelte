<script lang="ts">
  import {
    Button,
    Container,
    Form,
    InputGroup,
    Nav,
    NavLink,
    Offcanvas,
    Row,
  } from '@sveltestrap/sveltestrap'
  import Logs from '/src/Settings/Logs.svelte'
  import Advanced from '/src/Settings/Advanced.svelte'
  import General from '/src/Settings/General.svelte'
  import { CreateShortcut } from '/wailsjs/go/app/App'
  import BGLogo from '/src/libs/BackgroundLogo.svelte'
  import Fa from 'svelte-fa'
  import { faQuestion } from '@fortawesome/free-solid-svg-icons'
  import { conf, app } from '/src/libs/config'
  import windowsConf from '/src/assets/images/windows-conf-file.png'
  import { toast } from '/src/libs/funcs'
  import ConfigInput from '/src/libs/Input.svelte'
  import T, { _ } from '/src/libs/Translate.svelte'
  let { hidden = $bindable(false) } = $props()

  let activeTab: any = $state(Logs)
  let confHelp = $state(false)
  let confSpin = $state(false)

  function createWindowsShortcut(e: MouseEvent) {
    e.preventDefault()
    CreateShortcut().then(
      msg => toast('info', msg),
      error => toast('error', error),
    )
  }
</script>

<BGLogo {hidden} url="golift">
  <div class="settings">
    <Container fluid>
      <Row>
        <p>{$_('main_application_settings')}</p>
        <Form class="Settings">
          <div
            onmouseenter={() => {
              confSpin = true
            }}
            onmouseleave={() => {
              confSpin = false
            }}
            role="link"
            tabindex="-1">
            <InputGroup>
              <ConfigInput locked type="text" id="File" placement="bottom" />
              <Button
                onclick={e => {
                  e.preventDefault()
                  confHelp = !confHelp
                }}>
                <Fa primaryColor="cyan" spin={confSpin} icon={faQuestion} />
              </Button>
            </InputGroup>
          </div>
          <br />
          <Nav tabs fill>
            <NavLink
              href="#"
              onclick={() => (activeTab = General)}
              active={activeTab == General}>
              {$_('words.General')}
            </NavLink>
            <NavLink
              href="#"
              onclick={() => (activeTab = Logs)}
              active={activeTab == Logs}>
              {$_('words.Logs')}
            </NavLink>
            <NavLink
              href="#"
              onclick={() => (activeTab = Advanced)}
              active={activeTab == Advanced}>
              {$_('words.Advanced')}
            </NavLink>
          </Nav>
          <br />
          {const ActiveTab = $derived(activeTab)}
          <ActiveTab />
        </Form>
      </Row>
    </Container>
  </div>

  <Offcanvas
    style="width:50%;min-width:390px;max-width:550px"
    class={$conf.Dark ? 'bg-secondary' : 'bg-light'}
    isOpen={confHelp}
    toggle={() => {
      confHelp = !confHelp
    }}
    header={$_('customconfig.CustomConfigPath')}
    placement="end">
    {#if $app.IsLinux}
      <p><T id="customconfig.linuxHelp" title={$app.Title} name={$app.Name} /></p>
      <h5>{$_('words.Example')}</h5>
      <p>
        <code>{$app.Name} -c /path/to/{$app.Name}.conf</code><br />
        {$_('customconfig.Withafullpath')}:<br />
        <code>{$app.Exe} -c {$app.Home}/.{$app.Name}/{$app.Name}.conf</code><br />
        {$_('customconfig.Makeabashscript')}
      </p>
    {:else if $app.IsMac}
      <p><T id="customconfig.macHelp" title={$app.Title} name={$app.Name} /></p>
    {:else}
      <p><T id="customconfig.winHelp" title={$app.Title} name={$app.Name} /></p>
      <p>
        <T id="customconfig.winCustom" title={$app.Title} name={$app.Name} />
        <br />
        <Button size="sm" color="info" onclick={createWindowsShortcut}>
          {$_('customconfig.CreateShortcut')}
        </Button>
      </p>
      <h5>{$_('words.Directions')}</h5>
      <ol><T id="customconfig.winDirectionList" name={$app.Name} /></ol>
      <h5>{$_('words.Example')}</h5>
      <img width="100%" alt={$_('screenshotofshortcutwindow')} src={windowsConf} />
    {/if}
  </Offcanvas>
</BGLogo>

<style>
  .settings :global(.setting-name) {
    min-width: max-content;
    width: 25%;
    max-width: 200px;
  }

  .settings :global(.input-group),
  .settings :global(.mb-3) {
    margin-bottom: 3px !important;
  }
</style>
