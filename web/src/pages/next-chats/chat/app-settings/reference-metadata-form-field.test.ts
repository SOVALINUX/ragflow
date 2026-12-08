import {
  buildReferenceMetadataValue,
  getReferenceMetadataMode,
  parseMetadataFields,
} from './reference-metadata-form-field';

describe('reference metadata form field', () => {
  it('maps stored values to modes', () => {
    expect(getReferenceMetadataMode(undefined)).toBe('none');
    expect(getReferenceMetadataMode({ include: false, fields: ['a'] })).toBe(
      'none',
    );
    expect(getReferenceMetadataMode({ include: true })).toBe('all');
    expect(getReferenceMetadataMode({ include: true, fields: ['a'] })).toBe(
      'selected',
    );
  });

  it('builds the wire value per mode', () => {
    expect(buildReferenceMetadataValue('all', ['a'])).toEqual({
      include: true,
    });
    expect(buildReferenceMetadataValue('none', ['a'])).toEqual({
      include: false,
    });
    expect(buildReferenceMetadataValue('selected', ['a'])).toEqual({
      include: true,
      fields: ['a'],
    });
  });

  it('parses comma separated field names', () => {
    expect(parseMetadataFields(' source_date, ,doc_type ')).toEqual([
      'source_date',
      'doc_type',
    ]);
  });
});
