<script lang="ts">
  import { _ } from '/src/libs/Translate.svelte'
  import Footer from './fragments/footer.svelte'
  import SelectAll from './fragments/selectAllHeader.svelte'
  import SelectRow from './fragments/selectAllRow.svelte'
  import {
    Alert,
    Badge,
    Button,
    FormGroup,
    Input,
    InputGroup,
    InputGroupText,
    Modal,
    ModalBody,
    ModalFooter,
    ModalHeader,
    Table,
    Tooltip,
  } from '@sveltestrap/sveltestrap'
  import { toast } from '/src/libs/funcs'
  import {
    AddCustomFormat,
    CustomFormatSchema,
    CustomFormats,
    ParseRelease,
    UpdateCustomFormat,
  } from '/wailsjs/go/starrs/Starrs'
  import { asBoolean } from './configFields'
  import {
    cloneFormat,
    emptyFormat,
    enrichFormat,
    fieldDisplay,
    specFromSchema,
    toFormatInput,
    type CustomFormat,
    type FormatField,
    type FormatSchema,
    type FormatSpec,
  } from './customFormatView'
  import { onDestroy } from 'svelte'
  import type { Instance } from '/src/libs/config'

  let {
    tab = $bindable(),
    info = $bindable(),
    instance = $bindable(),
    updating = $bindable(),
    mutating = $bindable(false),
    selected = $bindable({}),
    str = $bindable(''),
    form = $bindable(undefined),
  } = $props()

  let all = $state(false)
  str = JSON.stringify(info)
  form = JSON.parse(str)

  let schema = $state<FormatSchema[]>([])
  let schemaError = $state('')
  let editorOpen = $state(false)
  let editor = $state<CustomFormat>(emptyFormat())
  let editorError = $state('')
  let parseTitle = $state('')
  let parseResult = $state<any>(undefined)
  let parseError = $state('')
  let addConditionValue = $state('')
  let addConditionKey = $state(0)
  let alive = true
  onDestroy(() => {
    alive = false
  })

  function instanceKey(inst: Instance | undefined): string {
    if (!inst) return ''
    return JSON.stringify([inst.App, inst.Name, inst.URL, inst.Key])
  }

  function stillCurrent(requestKey: string) {
    return alive && instanceKey(instance) == requestKey
  }

  async function loadSchema() {
    if (!instance) return
    await CustomFormatSchema(instance).then(
      (resp: FormatSchema[]) => {
        schema = resp ?? []
        schemaError = ''
      },
      (err: string) => {
        schemaError = err
      },
    )
  }

  void loadSchema()

  function openEditor(format?: CustomFormat) {
    editor = enrichFormat(format ? cloneFormat(format) : emptyFormat(), schema)
    editor.includeCustomFormatWhenRenaming = asBoolean(
      editor.includeCustomFormatWhenRenaming,
    )
    editor.specifications = (editor.specifications ?? []).map(spec => ({
      ...spec,
      negate: asBoolean(spec.negate),
      required: asBoolean(spec.required),
      fields: (spec.fields ?? []).map(field => ({
        ...field,
        value:
          field.type == 'checkbox' || typeof field.value == 'boolean'
            ? asBoolean(field.value)
            : field.value,
      })),
    }))
    editorError = ''
    addConditionValue = ''
    editorOpen = true
  }

  function addCondition(implementation: string, presetName = '') {
    const item = schema.find(entry => entry.implementation == implementation)
    if (!item) return
    const preset = item.presets?.find(entry => entry.name == presetName)
    editor.specifications = [...editor.specifications, specFromSchema(item, preset)]
  }

  function removeCondition(index: number) {
    editor.specifications = editor.specifications.filter((_, idx) => idx != index)
  }

  function setBusy(busy: boolean) {
    updating = busy
    mutating = busy
  }

  async function saveFormat() {
    const requestKey = instanceKey(instance)
    const requestInstance = instance
    setBusy(true)
    editorError = ''
    const payload = toFormatInput(editor)
    const save = payload.id ? UpdateCustomFormat : AddCustomFormat
    await save(requestInstance, payload).then(
      async (resp: any) => {
        if (!stillCurrent(requestKey)) return
        toast('success', resp.Msg)
        editorOpen = false
        await reloadFormats(requestInstance, requestKey)
      },
      (err: string) => {
        if (!stillCurrent(requestKey)) return
        editorError = err
        toast('error', err)
      },
    )
    if (!stillCurrent(requestKey)) return
    setBusy(false)
  }

  async function reloadFormats(
    requestInstance = instance,
    requestKey = instanceKey(instance),
  ) {
    const formats = await CustomFormats(requestInstance)
    if (!stillCurrent(requestKey)) return
    info = formats
    str = JSON.stringify(formats)
    form = JSON.parse(str)
  }

  async function testParse() {
    const requestKey = instanceKey(instance)
    const requestInstance = instance
    parseError = ''
    parseResult = undefined
    if (!parseTitle.trim()) return
    setBusy(true)
    await ParseRelease(requestInstance, parseTitle.trim()).then(
      (resp: any) => {
        if (!stillCurrent(requestKey)) return
        parseResult = resp
      },
      (err: string) => {
        if (!stillCurrent(requestKey)) return
        parseError = err
      },
    )
    if (!stillCurrent(requestKey)) return
    setBusy(false)
  }

  function fieldOptions(field: FormatField) {
    return field.selectOptions ?? []
  }

  function conditionDetail(spec: FormatSpec) {
    const values = (spec.fields ?? []).map(fieldDisplay).filter(Boolean).join(', ')
    const flags = [
      asBoolean(spec.negate) ? $_('instances.Negate') : '',
      asBoolean(spec.required) ? $_('instances.Required') : '',
    ]
      .filter(Boolean)
      .join(', ')
    if (!values) return flags
    return flags ? `${values} (${flags})` : values
  }
</script>

<p>{$_('instances.CustomFormatsHelp')}</p>

<InputGroup class="mb-3">
  <InputGroupText id="parse-title">{$_('instances.TestParsing')}</InputGroupText>
  <Tooltip target="parse-title">{$_('instances.TestParsingHelp')}</Tooltip>
  <Input
    bind:value={parseTitle}
    disabled={updating}
    placeholder={$_('instances.TestParsingPlaceholder')} />
  <Button color="primary" disabled={updating || !parseTitle.trim()} onclick={testParse}>
    {$_('words.Test')}
  </Button>
  <Button color="success" disabled={updating} onclick={() => openEditor()}>
    {$_('instances.AddCustomFormat')}
  </Button>
</InputGroup>

{#if schemaError}
  <Alert color="warning">{schemaError}</Alert>
{/if}
{#if parseError}
  <Alert color="danger">{parseError}</Alert>
{/if}
{#if parseResult}
  <Alert color="info">
    <strong>{$_('instances.MatchedFormats')}:</strong>
    {#if parseResult.customFormats?.length}
      {parseResult.customFormats.map((item: any) => item.name).join(', ')}
      ({$_('instances.CustomFormatScore')}: {parseResult.customFormatScore ?? 0})
      <div class="small">{$_('instances.CustomFormatScoreHelp')}</div>
    {:else}
      {$_('instances.NoMatchedFormats')}
    {/if}
  </Alert>
{/if}

{#if !info?.length}
  <Alert color="secondary">{$_('instances.NoCustomFormats')}</Alert>
{:else}
  <Table bordered>
    <tr>
      <SelectAll bind:all bind:selected bind:updating icon="check2-all" />
      <th>{$_('words.Name')}</th>
      <th>
        <span id="rename-help">{$_('instances.IncludeCFWhenRenaming')}</span>
        <Tooltip target="rename-help">
          {$_('instances.IncludeCFWhenRenamingHelp')}
        </Tooltip>
      </th>
      <th>
        <span id="conditions-help">{$_('instances.Conditions')}</span>
        <Tooltip target="conditions-help">{$_('instances.ConditionsHelp')}</Tooltip>
      </th>
      <th></th>
    </tr>
    {#each info as format, idx (format.id)}
      {#if format}
        <SelectRow {updating} bind:selected id={info[idx].id}>
          <td>
            <a
              href="/"
              onclick={e => {
                e.preventDefault()
                openEditor(format)
              }}>
              {format.name}
            </a>
          </td>
          <td>
            <Badge
              color={format.includeCustomFormatWhenRenaming ? 'success' : 'secondary'}>
              {format.includeCustomFormatWhenRenaming
                ? $_('configvalues.Enabled')
                : $_('configvalues.Disabled')}
            </Badge>
          </td>
          <td>
            {#if format.specifications?.length}
              {#each format.specifications as spec, specIdx (spec.name + specIdx)}
                <div class="condition">
                  <Badge color={spec.negate ? 'warning' : 'info'}>
                    {spec.implementationName || spec.implementation}
                  </Badge>
                  {conditionDetail(spec)}
                </div>
              {/each}
            {:else}
              <span class="text-muted">{$_('instances.NoConditions')}</span>
            {/if}
          </td>
          <td>
            <a
              href="/"
              onclick={e => {
                e.preventDefault()
                if (!updating) openEditor(format)
              }}>
              {$_('words.Change')}
            </a>
          </td>
        </SelectRow>
      {/if}
    {/each}
  </Table>
{/if}

{#if tab}
  <Footer
    noForce
    {instance}
    {tab}
    bind:selected
    bind:updating
    bind:mutating
    bind:info
    bind:form
    bind:str />
{/if}

<Modal body size="lg" scrollable isOpen={editorOpen} toggle={() => (editorOpen = false)}>
  <ModalHeader toggle={() => (editorOpen = false)}>
    {editor.id ? $_('instances.EditCustomFormat') : $_('instances.AddCustomFormat')}
  </ModalHeader>
  <ModalBody>
    <FormGroup>
      <InputGroup>
        <InputGroupText>{$_('words.Name')}</InputGroupText>
        <Input bind:value={editor.name} disabled={updating} />
      </InputGroup>
    </FormGroup>
    <FormGroup>
      <InputGroup>
        <InputGroupText id="rename-edit">
          {$_('instances.IncludeCFWhenRenaming')}
        </InputGroupText>
        <Tooltip target="rename-edit">
          {$_('instances.IncludeCFWhenRenamingHelp')}
        </Tooltip>
        <Input
          type="select"
          bind:value={editor.includeCustomFormatWhenRenaming}
          disabled={updating}>
          <option value={true}>{$_('configvalues.Enabled')}</option>
          <option value={false}>{$_('configvalues.Disabled')}</option>
        </Input>
      </InputGroup>
    </FormGroup>

    <h5>{$_('instances.Conditions')}</h5>
    <p>{$_('instances.ConditionsHelp')}</p>

    {#each editor.specifications as spec, specIdx (spec.name + specIdx)}
      <div class="editor-condition">
        <InputGroup>
          <InputGroupText>{$_('words.Name')}</InputGroupText>
          <Input bind:value={spec.name} disabled={updating} />
          <Button
            color="danger"
            disabled={updating}
            onclick={() => removeCondition(specIdx)}>
            {$_('words.Delete')}
          </Button>
        </InputGroup>
        <div class="text-muted mb-2">
          {spec.implementationName || spec.implementation}
          {#if spec.infoLink}
            <open-browser href={spec.infoLink}>
              {$_('instances.ConditionDocs')}
            </open-browser>
          {/if}
        </div>
        <InputGroup class="mb-2">
          <InputGroupText id={'negate-' + specIdx}>
            {$_('instances.Negate')}
          </InputGroupText>
          <Tooltip target={'negate-' + specIdx}>{$_('instances.NegateHelp')}</Tooltip>
          <Input type="select" bind:value={spec.negate} disabled={updating}>
            <option value={true}>{$_('configvalues.Enabled')}</option>
            <option value={false}>{$_('configvalues.Disabled')}</option>
          </Input>
        </InputGroup>
        <InputGroup class="mb-2">
          <InputGroupText id={'required-' + specIdx}>
            {$_('instances.Required')}
          </InputGroupText>
          <Tooltip target={'required-' + specIdx}>{$_('instances.RequiredHelp')}</Tooltip>
          <Input type="select" bind:value={spec.required} disabled={updating}>
            <option value={true}>{$_('configvalues.Enabled')}</option>
            <option value={false}>{$_('configvalues.Disabled')}</option>
          </Input>
        </InputGroup>
        {#each spec.fields as field, fieldIdx (field.name + fieldIdx)}
          <InputGroup class="mb-2">
            <InputGroupText id={'field-' + specIdx + '-' + fieldIdx}>
              {field.label || field.name}
            </InputGroupText>
            {#if field.helpText}
              <Tooltip target={'field-' + specIdx + '-' + fieldIdx}>
                {field.helpText}
              </Tooltip>
            {/if}
            {#if field.type == 'select'}
              <Input type="select" bind:value={field.value} disabled={updating}>
                {#each fieldOptions(field) as option (String(option.value))}
                  <option value={option.value}>{option.name}</option>
                {/each}
              </Input>
            {:else if field.type == 'checkbox' || typeof field.value == 'boolean'}
              <Input type="select" bind:value={field.value} disabled={updating}>
                <option value={true}>{$_('configvalues.Enabled')}</option>
                <option value={false}>{$_('configvalues.Disabled')}</option>
              </Input>
            {:else if field.type == 'number' || field.name == 'min' || field.name == 'max'}
              <Input type="number" bind:value={field.value} disabled={updating} />
            {:else}
              <Input type="text" bind:value={field.value} disabled={updating} />
            {/if}
          </InputGroup>
        {/each}
      </div>
    {/each}

    <InputGroup class="mt-2">
      <InputGroupText>{$_('instances.AddCondition')}</InputGroupText>
      {#key addConditionKey}
        <Input
          type="select"
          bind:value={addConditionValue}
          disabled={updating || !schema.length}
          onchange={() => {
            if (!addConditionValue) return
            const [implementation, preset] = addConditionValue.split('::')
            addCondition(implementation, preset)
            addConditionValue = ''
            addConditionKey += 1
          }}>
          <option value="">{$_('instances.ChooseCondition')}</option>
          {#each schema as item (item.implementation)}
            <option value={item.implementation}>
              {item.implementationName || item.implementation}
            </option>
            {#each item.presets ?? [] as preset (item.implementation + preset.name)}
              <option value={item.implementation + '::' + preset.name}>
                {item.implementationName}: {preset.name}
              </option>
            {/each}
          {/each}
        </Input>
      {/key}
    </InputGroup>

    {#if editorError}
      <Alert class="mt-2" color="danger">{editorError}</Alert>
    {/if}
  </ModalBody>
  <ModalFooter>
    <Button color="secondary" onclick={() => (editorOpen = false)}>
      {$_('words.Cancel')}
    </Button>
    <Button
      color="success"
      disabled={updating || !editor.name.trim() || !editor.specifications.length}
      onclick={saveFormat}>
      {$_('words.Save')}
    </Button>
  </ModalFooter>
</Modal>

<style>
  .condition {
    margin-bottom: 0.25rem;
  }

  .editor-condition {
    border: 1px solid var(--bs-border-color, #444);
    border-radius: 0.375rem;
    padding: 0.75rem;
    margin-bottom: 0.75rem;
  }
</style>
