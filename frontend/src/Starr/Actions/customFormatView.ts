import { asBoolean } from './configFields'

export type FormatOption = { value: number | string; name: string }

export type FormatField = {
  name: string
  label?: string
  helpText?: string
  type?: string
  value?: unknown
  selectOptions?: FormatOption[]
}

export type FormatSpec = {
  name: string
  implementation: string
  implementationName?: string
  infoLink?: string
  negate: boolean
  required: boolean
  fields: FormatField[]
}

export type FormatPreset = FormatSpec & { name: string }

export type FormatSchema = FormatSpec & { presets?: FormatPreset[] }

export type CustomFormat = {
  id?: number
  name: string
  includeCustomFormatWhenRenaming: boolean
  specifications: FormatSpec[]
}

export function cloneFormat<T>(value: T): T {
  return JSON.parse(JSON.stringify(value))
}

export function emptyFormat(): CustomFormat {
  return { name: '', includeCustomFormatWhenRenaming: false, specifications: [] }
}

export function enrichFormat(format: CustomFormat, schema: FormatSchema[]): CustomFormat {
  return {
    ...format,
    specifications: (format.specifications ?? []).map(spec => enrichSpec(spec, schema)),
  }
}

export function enrichSpec(spec: FormatSpec, schema: FormatSchema[]): FormatSpec {
  const item = schema.find(entry => entry.implementation == spec.implementation)
  if (!item) return spec
  return {
    ...spec,
    implementationName: spec.implementationName || item.implementationName,
    infoLink: spec.infoLink || item.infoLink,
    fields: (spec.fields ?? []).map(field => {
      const meta = (item.fields ?? []).find(entry => entry.name == field.name)
      return {
        ...meta,
        ...field,
        label: field.label || meta?.label,
        helpText: field.helpText || meta?.helpText,
        type: field.type || meta?.type,
        selectOptions: field.selectOptions?.length
          ? field.selectOptions
          : meta?.selectOptions,
      }
    }),
  }
}

export function specFromSchema(schema: FormatSchema, preset?: FormatPreset): FormatSpec {
  const source = preset ?? schema
  return {
    name: preset?.name ?? schema.implementationName ?? schema.implementation,
    implementation: schema.implementation,
    implementationName: schema.implementationName,
    infoLink: schema.infoLink,
    negate: Boolean(source.negate),
    required: Boolean(source.required),
    fields: cloneFormat(source.fields ?? schema.fields ?? []).map(field => ({
      ...field,
      value: field.value ?? defaultFieldValue(field),
    })),
  }
}

export function defaultFieldValue(field: FormatField): unknown {
  if (field.type == 'select') return field.selectOptions?.[0]?.value ?? 0
  if (field.name == 'min' || field.name == 'max') return 0
  return ''
}

export function fieldDisplay(field: FormatField): string {
  if (typeof field.value == 'boolean') {
    if (!field.value) return ''
    return field.label || field.name
  }
  if (field.selectOptions?.length) {
    const match = field.selectOptions.find(option => option.value == field.value)
    if (match) return match.name
  }
  if (field.value === undefined || field.value === null || field.value === '')
    return 'any'
  return String(field.value)
}

export function specSummary(spec: FormatSpec): string {
  const type = spec.implementationName || spec.implementation
  const values = (spec.fields ?? []).map(fieldDisplay).filter(Boolean).join(', ')
  const flags = [
    asBoolean(spec.negate) ? 'Negated' : '',
    asBoolean(spec.required) ? 'Required' : '',
  ]
    .filter(Boolean)
    .join(', ')
  const detail = values ? `${type}: ${values}` : type
  return flags ? `${detail} (${flags})` : detail
}

export function toFormatInput(format: CustomFormat): CustomFormat {
  return {
    id: format.id,
    name: format.name.trim(),
    includeCustomFormatWhenRenaming: asBoolean(format.includeCustomFormatWhenRenaming),
    specifications: (format.specifications ?? []).map(spec => ({
      name: spec.name.trim() || spec.implementationName || spec.implementation,
      implementation: spec.implementation,
      implementationName: spec.implementationName,
      infoLink: spec.infoLink,
      negate: asBoolean(spec.negate),
      required: asBoolean(spec.required),
      fields: (spec.fields ?? []).map(field => ({
        name: field.name,
        value:
          field.type == 'checkbox' || typeof field.value == 'boolean'
            ? asBoolean(field.value)
            : field.value,
      })),
    })),
  }
}
