import { fireEvent, render, screen, waitFor } from '@testing-library/svelte'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import CustomFormats from './CustomFormats.svelte'

const instance = {
  App: 'Radarr' as const,
  Name: 'Radarr',
  URL: 'http://127.0.0.1:7878',
  User: '',
  Pass: '',
  Key: 'test-key',
  DBPath: '',
  SSL: false,
  Form: false,
  Timeout: 5,
}

const schema = [
  {
    implementation: 'ReleaseTitleSpecification',
    implementationName: 'Release Title',
    negate: false,
    required: false,
    fields: [{ name: 'value', label: 'Regular Expression', type: 'textbox', value: '' }],
  },
]

const format = {
  id: 1,
  name: 'My Format',
  includeCustomFormatWhenRenaming: false,
  specifications: [
    {
      name: 'x265',
      implementation: 'ReleaseTitleSpecification',
      implementationName: 'Release Title',
      negate: false,
      required: false,
      fields: [{ name: 'value', value: 'x265' }],
    },
  ],
}

describe('CustomFormats', () => {
  const api = {
    CustomFormats: vi.fn(),
    CustomFormatSchema: vi.fn(),
    AddCustomFormat: vi.fn(),
    UpdateCustomFormat: vi.fn(),
    ParseRelease: vi.fn(),
    DeleteCustomFormats: vi.fn(),
  }

  beforeEach(() => {
    api.CustomFormats.mockReset().mockResolvedValue([format])
    api.CustomFormatSchema.mockReset().mockResolvedValue(schema)
    api.AddCustomFormat.mockReset().mockResolvedValue({ Msg: 'added', Data: format })
    api.UpdateCustomFormat.mockReset().mockResolvedValue({ Msg: 'saved', Data: format })
    api.ParseRelease.mockReset().mockResolvedValue({ customFormats: [] })
    api.DeleteCustomFormats.mockReset().mockResolvedValue('deleted')
    ;(window as any).go = { starrs: { Starrs: api } }
  })

  function renderFormats(overrides: Record<string, unknown> = {}) {
    return render(CustomFormats, {
      props: {
        tab: { id: 'CustomFormats' },
        info: [format],
        instance,
        updating: false,
        mutating: false,
        selected: {},
        str: '',
        form: [format],
        ...overrides,
      },
    })
  }

  it('clears the busy state when the post-save reload fails', async () => {
    api.CustomFormats.mockRejectedValue('reload failed')
    const props = {
      tab: { id: 'CustomFormats' },
      info: [format],
      instance,
      updating: false,
      mutating: false,
      selected: {},
      str: '',
      form: [format],
    }
    render(CustomFormats, { props })

    await fireEvent.click(screen.getByRole('button', { name: 'Add Custom Format' }))
    await fireEvent.input(screen.getByRole('textbox', { name: 'Name' }), {
      target: { value: 'New Format' },
    })
    await fireEvent.change(screen.getByRole('combobox', { name: 'Add Condition' }), {
      target: { value: 'ReleaseTitleSpecification' },
    })
    await fireEvent.click(screen.getByRole('button', { name: 'Save' }))

    await waitFor(() => {
      expect(api.AddCustomFormat).toHaveBeenCalled()
    })
    await waitFor(() => {
      expect(props.updating).toBe(false)
      expect(props.mutating).toBe(false)
    })
  })

  async function openEditor() {
    await waitFor(() => {
      expect(api.CustomFormatSchema).toHaveBeenCalled()
    })
    await fireEvent.click(screen.getByText('My Format'))
    expect(await screen.findByRole('combobox', { name: 'Negate' })).toBeInTheDocument()
  }

  it('keeps focus while a condition name is edited', async () => {
    renderFormats()
    await openEditor()

    const [name, conditionName] = screen.getAllByRole('textbox', { name: 'Name' })
    conditionName.focus()
    await fireEvent.input(conditionName, { target: { value: 'x265 remux' } })

    expect(conditionName).toHaveValue('x265 remux')
    expect(conditionName).toHaveFocus()
    expect(name).toHaveValue('My Format')
  })

  it('labels condition inputs from their captions', async () => {
    renderFormats()
    await openEditor()

    expect(screen.getByRole('combobox', { name: 'Negate' })).toBeInTheDocument()
    expect(screen.getByRole('combobox', { name: 'Required' })).toBeInTheDocument()
    expect(screen.getByRole('textbox', { name: 'Regular Expression' })).toHaveValue(
      'x265',
    )
  })

  it('does not open the editor while an update is running', async () => {
    renderFormats({ updating: true })
    await fireEvent.click(screen.getByText('My Format'))
    expect(screen.queryByRole('combobox', { name: 'Negate' })).not.toBeInTheDocument()
  })

  it('reloads remaining formats after a failed delete and escapes the error', async () => {
    api.DeleteCustomFormats.mockRejectedValue('<img src=x onerror=alert(1)>')
    api.CustomFormats.mockResolvedValue([])
    renderFormats({ selected: { 1: true } })

    await fireEvent.click(screen.getByRole('button', { name: 'Delete 1 Selected' }))

    await waitFor(() => {
      expect(api.DeleteCustomFormats).toHaveBeenCalled()
    })
    await waitFor(() => {
      expect(screen.queryByText('My Format')).not.toBeInTheDocument()
    })
    expect(screen.getByText(/ERROR: <img src=x onerror=alert\(1\)>/)).toBeInTheDocument()
    expect(document.querySelector('img')).toBeNull()
  })

  it('reloads the schema when the instance changes', async () => {
    const view = renderFormats()
    await waitFor(() => {
      expect(api.CustomFormatSchema).toHaveBeenCalledTimes(1)
    })

    await view.rerender({
      tab: { id: 'CustomFormats' },
      info: [format],
      instance: { ...instance, Name: 'Radarr 4K', URL: 'http://127.0.0.1:7879' },
      updating: false,
      mutating: false,
      selected: {},
      str: '',
      form: [format],
    })

    await waitFor(() => {
      expect(api.CustomFormatSchema).toHaveBeenCalledTimes(2)
    })
  })
})
