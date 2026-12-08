import {
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form';
import { Input } from '@/components/ui/input';
import { SelectWithSearch } from '@/components/originui/select-with-search';
import { useState } from 'react';
import { useFormContext } from 'react-hook-form';
import { useTranslation } from 'react-i18next';

export type ReferenceMetadataValue = {
  include: boolean;
  fields?: string[];
};

export type ReferenceMetadataMode = 'all' | 'none' | 'selected';

export function getReferenceMetadataMode(
  value?: ReferenceMetadataValue | null,
): ReferenceMetadataMode {
  if (!value?.include) {
    return 'none';
  }
  return Array.isArray(value.fields) ? 'selected' : 'all';
}

// "all" omits fields (every key), "none" switches metadata off, "selected" is an
// allowlist; the backend treats an empty allowlist as none.
export function buildReferenceMetadataValue(
  mode: ReferenceMetadataMode,
  fields: string[],
): ReferenceMetadataValue {
  switch (mode) {
    case 'all':
      return { include: true };
    case 'selected':
      return { include: true, fields };
    default:
      return { include: false };
  }
}

export function parseMetadataFields(text: string): string[] {
  return text
    .split(',')
    .map((field) => field.trim())
    .filter(Boolean);
}

interface ReferenceMetadataFormFieldProps {
  name: string;
}

// Which document-level metadata (source_date, doc_type, ...) the chat shows to
// the model in its prompt and returns in the references.
export function ReferenceMetadataFormField({
  name,
}: ReferenceMetadataFormFieldProps) {
  const { t } = useTranslation();
  const form = useFormContext();
  const [fieldsText, setFieldsText] = useState<string>(() =>
    (
      (form.getValues(name) as ReferenceMetadataValue | undefined)?.fields ?? []
    ).join(', '),
  );

  return (
    <FormField
      control={form.control}
      name={name}
      render={({ field }) => {
        const value = field.value as ReferenceMetadataValue | undefined;
        const mode = getReferenceMetadataMode(value);
        return (
          <FormItem>
            <FormLabel tooltip={t('chat.referenceMetadataTip')}>
              {t('chat.referenceMetadata')}
            </FormLabel>
            <FormControl>
              <SelectWithSearch
                value={mode}
                disabled={field.disabled}
                options={[
                  { value: 'none', label: t('chat.referenceMetadataNone') },
                  { value: 'all', label: t('chat.referenceMetadataAll') },
                  {
                    value: 'selected',
                    label: t('chat.referenceMetadataSelected'),
                  },
                ]}
                onChange={(next) =>
                  field.onChange(
                    buildReferenceMetadataValue(
                      next as ReferenceMetadataMode,
                      parseMetadataFields(fieldsText),
                    ),
                  )
                }
              ></SelectWithSearch>
            </FormControl>
            {mode === 'selected' && (
              <Input
                value={fieldsText}
                disabled={field.disabled}
                placeholder={t('chat.referenceMetadataFieldsPlaceholder')}
                onChange={(e) => {
                  setFieldsText(e.target.value);
                  field.onChange(
                    buildReferenceMetadataValue(
                      'selected',
                      parseMetadataFields(e.target.value),
                    ),
                  );
                }}
              />
            )}
            <FormMessage />
          </FormItem>
        );
      }}
    />
  );
}
