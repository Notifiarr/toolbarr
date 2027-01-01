import { describe, expect, it } from 'vitest'
import {
  emptyFormat,
  enrichFormat,
  fieldDisplay,
  specFromSchema,
  specSummary,
  toFormatInput,
} from './customFormatView'

const titleSchema = {
  name: '',
  implementation: 'ReleaseTitleSpecification',
  implementationName: 'Release Title',
  negate: false,
  required: false,
  fields: [{ name: 'value', label: 'Regular Expression', type: 'textbox', value: '' }],
  presets: [
    {
      name: 'x265',
      implementation: 'ReleaseTitleSpecification',
      implementationName: 'Release Title',
      negate: false,
      required: false,
      fields: [{ name: 'value', type: 'textbox', value: '(((x|h)\\.?265)|(HEVC))' }],
    },
  ],
}

describe('customFormatView', () => {
  it('summarizes a negated required condition', () => {
    expect(
      specSummary({
        name: 'English',
        implementation: 'LanguageSpecification',
        implementationName: 'Language',
        negate: true,
        required: true,
        fields: [
          { name: 'value', value: 1, selectOptions: [{ value: 1, name: 'English' }] },
        ],
      }),
    ).toBe('Language: English (Negated, Required)')
  })

  it('builds a condition from a schema preset', () => {
    const spec = specFromSchema(titleSchema, titleSchema.presets[0])
    expect(spec.name).toBe('x265')
    expect(spec.fields[0].value).toBe('(((x|h)\\.?265)|(HEVC))')
  })

  it('keeps only the fields Starr needs when saving', () => {
    const payload = toFormatInput({
      ...emptyFormat(),
      name: '  HEVC  ',
      specifications: [specFromSchema(titleSchema, titleSchema.presets[0])],
    })
    expect(payload.name).toBe('HEVC')
    expect(payload.specifications[0].fields[0]).toEqual({
      name: 'value',
      value: '(((x|h)\\.?265)|(HEVC))',
    })
  })

  it('shows select labels instead of raw ids', () => {
    expect(
      fieldDisplay({
        name: 'value',
        value: 7,
        selectOptions: [{ value: 7, name: 'Bluray' }],
      }),
    ).toBe('Bluray')
  })

  it('fills missing field labels from the schema', () => {
    const format = enrichFormat(
      {
        name: 'English',
        includeCustomFormatWhenRenaming: false,
        specifications: [
          {
            name: 'English',
            implementation: 'LanguageSpecification',
            negate: false,
            required: false,
            fields: [{ name: 'value', value: 1 }],
          },
        ],
      },
      [
        {
          name: '',
          implementation: 'LanguageSpecification',
          implementationName: 'Language',
          negate: false,
          required: false,
          fields: [
            {
              name: 'value',
              label: 'Language',
              type: 'select',
              selectOptions: [{ value: 1, name: 'English' }],
            },
          ],
        },
      ],
    )
    expect(format.specifications[0].fields[0].label).toBe('Language')
    expect(fieldDisplay(format.specifications[0].fields[0])).toBe('English')
  })

  it('hides disabled boolean condition fields', () => {
    expect(fieldDisplay({ name: 'exceptLanguage', value: false })).toBe('')
    expect(
      fieldDisplay({ name: 'exceptLanguage', label: 'Except Language', value: true }),
    ).toBe('Except Language')
  })
})
