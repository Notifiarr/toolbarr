<script lang="ts">
  import type { Instance } from '/src/libs/config'
  import type { Tab } from './fragments/tabs.svelte'
  import { _ } from '/src/libs/Translate.svelte'
  import Footer from './fragments/footer.svelte'
  import { count } from '/src/libs/funcs'
  import Dropdown from './fragments/dropdown.svelte'
  import TDInput from './fragments/tableInput.svelte'
  import ModalInput from './fragments/modalInput.svelte'
  import ConfigModal from './fragments/configModal.svelte'
  import {
    Badge,
    Input,
    InputGroup,
    InputGroupText,
    Table,
    Tooltip,
  } from '@sveltestrap/sveltestrap'
  import SelectAll from './fragments/selectAllHeader.svelte'
  import SelectRow from './fragments/selectAllRow.svelte'
  import Columns from './fragments/columns.svelte'
  import { columnShown, type ColumnOption } from './columns'
  let {
    tab = $bindable(),
    info = $bindable(),
    instance = $bindable(),
    updating = $bindable(),
    mutating = $bindable(false),
    footer = true,
    str = $bindable(''),
    form = $bindable(undefined),
    selected = $bindable({}),
  } = $props()

  let isOpen: { [key: number]: boolean } = $state({})
  let all: boolean = $state(false)
  str = JSON.stringify(info)
  const parsedForm = JSON.parse(str)
  let reactiveForm = $state(parsedForm)
  form = reactiveForm
  const columnOptions: ColumnOption[] = [
    { id: 'name', label: 'Name', locked: true },
    { id: 'upgradeAllowed', label: 'Upgrade Allowed' },
    { id: 'cutoff', label: 'Upgrade Until' },
  ]
  let visible: Record<string, boolean> = $state({})
</script>

{#if footer}
  <Columns tab="QualityProfiles" options={columnOptions} bind:visible />
{/if}

<Table bordered>
  <tr>
    <SelectAll bind:all bind:selected bind:updating icon="check2-all" />
    <th>{$_('words.Name')}</th>
    {#if columnShown(visible, 'upgradeAllowed')}
      <th>
        <Dropdown bind:form {updating} starrApp={instance.App} field="upgradeAllowed" />
      </th>
    {/if}
    {#if columnShown(visible, 'cutoff')}
      <th>{$_('instances.UpgradeUntil')}</th>
    {/if}
  </tr>

  {#each info as profile, idx}
    {#if profile}
      <!-- When deleting a profile, this protects an error condition. -->
      <SelectRow {updating} bind:selected id={info[idx].id}>
        <td
          class={JSON.stringify(form[idx]) != JSON.stringify(profile)
            ? 'border-warning'
            : ''}>
          <span>
            <Badge color="primary" class="superbadge">
              {count(profile.items, 'allowed')}
            </Badge>
            <a
              href="/"
              style="padding-left:0"
              onclick={e => {
                e.preventDefault()
                isOpen[idx] = !updating
              }}>
              {profile.name}
            </a>
          </span>
          <ConfigModal
            {info}
            {form}
            {idx}
            {str}
            id={profile.id}
            name={profile.name}
            bind:isOpen={isOpen[idx]}>
            <ModalInput
              {info}
              bind:form
              {idx}
              field="name"
              name="words.Name"
              type="text" />
            <h5>
              {$_('words.Profiles')}
              <div style="float:right"><Badge>{$_('words.Qualities')}</Badge></div>
            </h5>

            {#each profile.items as item, itemIdx}
              <InputGroup>
                <InputGroupText
                  class={item.allowed != form[idx].items[itemIdx].allowed
                    ? 'bg-warning'
                    : ''}>
                  <span>
                    <Input
                      type="switch"
                      bind:checked={form[idx].items[itemIdx].allowed} />
                  </span>
                </InputGroupText>
                {#if item.name}
                  <Tooltip target="qp{instance.App}name{item.id}">ID: {item.id}</Tooltip>
                  <Input
                    id="qp{instance.App}name{item.id}"
                    invalid={item.name != form[idx].items[itemIdx].name}
                    bind:value={form[idx].items[itemIdx].name} />
                {:else}
                  <Tooltip target="qp{instance.App}name{item.quality.id}">
                    ID: {item.quality.id} ({$_('words.Readonly')})
                  </Tooltip>
                  <Input
                    readonly
                    id="qp{instance.App}name{item.quality.id}"
                    value={item.quality.name} />
                {/if}
                <InputGroupText>{item.items ? item.items.length : 1}</InputGroupText>
              </InputGroup>
            {/each}<!-- /each profile.items as item, itemIdx -->
          </ConfigModal>
        </td>

        {#if columnShown(visible, 'upgradeAllowed')}
          <TDInput
            {idx}
            {info}
            {updating}
            bind:form
            field="upgradeAllowed"
            type="switch" />
        {/if}
        {#if columnShown(visible, 'cutoff')}
          <TDInput {idx} {info} {updating} bind:form field="cutoff" type="select">
            {#each profile.items as item}
              {#if item.allowed}
                <option
                  disabled={!form[idx].upgradeAllowed}
                  value={item.id !== undefined ? item.id : item.quality.id}>
                  {item.name !== undefined ? item.name : item.quality.name}
                </option>
              {/if}
            {/each}
          </TDInput>
        {/if}
      </SelectRow>
    {/if}<!-- /if (profile) -->
  {/each}<!-- /each info as profile, idx -->
</Table>

{#if tab}
  <Footer
    {instance}
    noForce
    {tab}
    bind:selected
    bind:updating
    bind:mutating
    bind:info
    bind:form
    bind:str
    importable />
{/if}
