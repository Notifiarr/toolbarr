<script lang="ts">
  import { _ } from '/src/libs/Translate.svelte'
  import Footer from './fragments/footer.svelte'
  import SelectAll from './fragments/selectAllHeader.svelte'
  import SelectRow from './fragments/selectAllRow.svelte'
  import Columns from './fragments/columns.svelte'
  import { columnShown, type ColumnOption } from './columns'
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

  type EditorSpec = FormatSpec & { uid: string }
  type EditorFormat = Omit<CustomFormat, 'specifications'> & {
    specifications: EditorSpec[]
  }

  let {
    tab = $bindable(),
    info = $bindable(),
    instance = $bindable(),
    updating = $bindable(),
    mutating = $bindable(false),
    footer = true,
    selected = $bindable({}),
    str = $bindable(''),
    form = $bindable(undefined),
  } = $props()

  let all = $state(false)
  str = JSON.stringify(info)
  form = JSON.parse(str)
  const columnOptions: ColumnOption[] = [
    { id: 'name', label: 'Name', locked: true },
    { id: 'rename', label: 'Include When Renaming' },
    { id: 'conditions', label: 'Conditions' },
    { id: 'edit', label: 'Change' },
  ]
  let visible: Record<string, boolean> = $state({})

  let schema = $state<FormatSchema[]>([])
  let schemaError = $state('')
  let editorOpen = $state(false)
  let editor = $state<EditorFormat>(emptyEditor())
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

  function conditionID() {
    return crypto.randomUUID()
  }

  function emptyEditor(): EditorFormat {
    return { ...emptyFormat(), specifications: [] }
  }

  function withConditionIDs(format: CustomFormat): EditorFormat {
    return {
      ...format,
      specifications: (format.specifications ?? []).map(spec => ({
        ...spec,
        uid: (spec as EditorSpec).uid || conditionID(),
      })),
    }
  }

  async function loadSchema(requestKey = instanceKey(instance)) {
    const requestInstance = instance
    if (!requestInstance) return
    schema = []
    schemaError = ''
    await CustomFormatSchema(requestInstance).then(
      (resp: FormatSchema[]) => {
        if (!stillCurrent(requestKey)) return
        schema = resp ?? []
        schemaError = ''
      },
      (err: string) => {
        if (!stillCurrent(requestKey)) return
        schema = []
        schemaError = err
      },
    )
  }

  $effect(() => {
    const requestKey = instanceKey(instance)
    if (!requestKey) return
    void loadSchema(requestKey)
  })

  function openEditor(format?: CustomFormat) {
    editor = withConditionIDs(
      enrichFormat(format ? cloneFormat(format) : emptyFormat(), schema),
    )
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
    editor.specifications = [
      ...editor.specifications,
      { ...specFromSchema(item, preset), uid: conditionID() },
    ]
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
    try {
      const resp: any = await save(requestInstance, payload)
      if (!stillCurrent(requestKey)) return
      toast('success', resp.Msg)
      editorOpen = false
      try {
        await reloadFormats(requestInstance, requestKey)
      } catch (err) {
        if (!stillCurrent(requestKey)) return
        toast('error', String(err))
      }
    } catch (err) {
      if (!stillCurrent(requestKey)) return
      editorError = String(err)
      toast('error', String(err))
    } finally {
      if (stillCurrent(requestKey)) setBusy(false)
    }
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

  function fieldID(specIdx: number, fieldIdx: number) {
    return 'cf-' + (instance?.App ?? 'app') + '-field-' + specIdx + '-' + fieldIdx
  }

  function conditionFieldID(kind: string, specIdx: number) {
    return 'cf-' + (instance?.App ?? 'app') + '-' + kind + '-' + specIdx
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
  {#if footer}
    <Columns tab="CustomFormats" options={columnOptions} bind:visible />
  {/if}
  <Table bordered>
    <tr>
      <SelectAll bind:all bind:selected bind:updating icon="check2-all" />
      <th>{$_('words.Name')}</th>
      {#if columnShown(visible, 'rename')}
        <th>
          <span id="rename-help">{$_('instances.IncludeCFWhenRenaming')}</span>
          <Tooltip target="rename-help">
            {$_('instances.IncludeCFWhenRenamingHelp')}
          </Tooltip>
        </th>
      {/if}
      {#if columnShown(visible, 'conditions')}
        <th>
          <span id="conditions-help">{$_('instances.Conditions')}</span>
          <Tooltip target="conditions-help">{$_('instances.ConditionsHelp')}</Tooltip>
        </th>
      {/if}
      {#if columnShown(visible, 'edit')}
        <th></th>
      {/if}
    </tr>
    {#each info as format, idx (format.id)}
      {#if format}
        <SelectRow {updating} bind:selected id={info[idx].id}>
          <td>
            <a
              href="/"
              onclick={e => {
                e.preventDefault()
                if (!updating) openEditor(format)
              }}>
              {format.name}
            </a>
          </td>
          {#if columnShown(visible, 'rename')}
            <td>
              <Badge
                color={format.includeCustomFormatWhenRenaming ? 'success' : 'secondary'}>
                {format.includeCustomFormatWhenRenaming
                  ? $_('configvalues.Enabled')
                  : $_('configvalues.Disabled')}
              </Badge>
            </td>
          {/if}
          {#if columnShown(visible, 'conditions')}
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
          {/if}
          {#if columnShown(visible, 'edit')}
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
          {/if}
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
    <div class="config-modal-form">
      <FormGroup>
        <InputGroup>
          <InputGroupText id="cf-format-name">{$_('words.Name')}</InputGroupText>
          <Input
            bind:value={editor.name}
            disabled={updating}
            aria-labelledby="cf-format-name" />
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
            disabled={updating}
            aria-labelledby="rename-edit">
            <option value={true}>{$_('configvalues.Enabled')}</option>
            <option value={false}>{$_('configvalues.Disabled')}</option>
          </Input>
        </InputGroup>
      </FormGroup>

      <h5>{$_('instances.Conditions')}</h5>
      <p>{$_('instances.ConditionsHelp')}</p>

      {#each editor.specifications as spec, specIdx (spec.uid)}
        <div class="editor-condition">
          <InputGroup>
            <InputGroupText id={conditionFieldID('name', specIdx)}>
              {$_('words.Name')}
            </InputGroupText>
            <Input
              bind:value={spec.name}
              disabled={updating}
              aria-labelledby={conditionFieldID('name', specIdx)} />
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
            <InputGroupText id={conditionFieldID('negate', specIdx)}>
              {$_('instances.Negate')}
            </InputGroupText>
            <Tooltip target={conditionFieldID('negate', specIdx)}>
              {$_('instances.NegateHelp')}
            </Tooltip>
            <Input
              type="select"
              bind:value={spec.negate}
              disabled={updating}
              aria-labelledby={conditionFieldID('negate', specIdx)}>
              <option value={true}>{$_('configvalues.Enabled')}</option>
              <option value={false}>{$_('configvalues.Disabled')}</option>
            </Input>
          </InputGroup>
          <InputGroup class="mb-2">
            <InputGroupText id={conditionFieldID('required', specIdx)}>
              {$_('instances.Required')}
            </InputGroupText>
            <Tooltip target={conditionFieldID('required', specIdx)}>
              {$_('instances.RequiredHelp')}
            </Tooltip>
            <Input
              type="select"
              bind:value={spec.required}
              disabled={updating}
              aria-labelledby={conditionFieldID('required', specIdx)}>
              <option value={true}>{$_('configvalues.Enabled')}</option>
              <option value={false}>{$_('configvalues.Disabled')}</option>
            </Input>
          </InputGroup>
          {#each spec.fields as field, fieldIdx (field.name + fieldIdx)}
            <InputGroup class="mb-2">
              <InputGroupText id={fieldID(specIdx, fieldIdx)}>
                {field.label || field.name}
              </InputGroupText>
              {#if field.helpText}
                <Tooltip target={fieldID(specIdx, fieldIdx)}>
                  {field.helpText}
                </Tooltip>
              {/if}
              {#if field.type == 'select'}
                <Input
                  type="select"
                  bind:value={field.value}
                  disabled={updating}
                  aria-labelledby={fieldID(specIdx, fieldIdx)}>
                  {#each fieldOptions(field) as option (String(option.value))}
                    <option value={option.value}>{option.name}</option>
                  {/each}
                </Input>
              {:else if field.type == 'checkbox' || typeof field.value == 'boolean'}
                <Input
                  type="select"
                  bind:value={field.value}
                  disabled={updating}
                  aria-labelledby={fieldID(specIdx, fieldIdx)}>
                  <option value={true}>{$_('configvalues.Enabled')}</option>
                  <option value={false}>{$_('configvalues.Disabled')}</option>
                </Input>
              {:else if field.type == 'number' || field.name == 'min' || field.name == 'max'}
                <Input
                  type="number"
                  bind:value={field.value}
                  disabled={updating}
                  aria-labelledby={fieldID(specIdx, fieldIdx)} />
              {:else}
                <Input
                  type="text"
                  bind:value={field.value}
                  disabled={updating}
                  aria-labelledby={fieldID(specIdx, fieldIdx)} />
              {/if}
            </InputGroup>
          {/each}
        </div>
      {/each}

      <InputGroup class="mt-2">
        <InputGroupText id="cf-add-condition">
          {$_('instances.AddCondition')}
        </InputGroupText>
        {#key addConditionKey}
          <Input
            type="select"
            bind:value={addConditionValue}
            disabled={updating || !schema.length}
            aria-labelledby="cf-add-condition"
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
    </div>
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

  .config-modal-form :global(.input-group),
  .config-modal-form :global(.mb-2),
  .config-modal-form :global(.mb-3) {
    margin-bottom: 3px !important;
  }
</style>
