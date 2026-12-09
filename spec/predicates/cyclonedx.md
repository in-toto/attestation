# Predicate type: CycloneDX

Type URI: https://cyclonedx.org/bom/v1

Version: 1

## Purpose

A Software Bill of Materials type following the [CycloneDX standard].

This allows representing "exportable", or "published" software artifacts,
services, vulnerability information, and more. For a complete list of
capabilities see [CycloneDX Capabilities].

## Prerequisites

The in-toto [attestation] framework and a [CycloneDX BOM generation tool].

## Model

This is a predicate type that fits within the larger [Attestation] framework.

## Schema

The schema of this predicate type is documented in the
[CycloneDX Specification].

### Parsing Rules

The parsing rules for the embedded document are documented in the
[CycloneDX Specification].

The predicate type `https://cyclonedx.org/bom/v1` identifies the
CycloneDX 1 family of JSON BOMs. The embedded BOM's `specVersion` must
identify a CycloneDX 1.x schema. The BOM's `version` field identifies the
revision of that BOM.

Consumers must validate the BOM against the schema for its declared
`specVersion` and reject BOMs that declare an unsupported schema version
for this predicate type. When a policy requires a particular capability
or profile, consumers must verify that the BOM meets the requirement and
that they can interpret the relevant data.

Development schemas and release candidates must be identified as such;
this specification does not imply support for an unreleased schema.

### Fields

The fields that make up this predicate type are documented in the
[CycloneDX Specification].

The `predicate` contains a JSON-encoded CycloneDX BOM.
The `subject` contains whatever software artifacts are to be associated with
this CycloneDX BOM document.

## Example

The digest below is illustrative and must be replaced with the artifact's
actual digest when producing an attestation.

```json
{
  "_type": "https://in-toto.io/Statement/v1",
  "subject": [
    {
      "name": "acme-library-1.0.0.bin",
      "digest": {
        "sha256": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
      }
    }
  ],
  "predicateType": "https://cyclonedx.org/bom/v1",
  "predicate": {
    "bomFormat": "CycloneDX",
    "specVersion": "1.4",
    "serialNumber": "urn:uuid:3e671687-395b-41f5-a30f-a58921a69b79",
    "version": 1,
    "metadata": {
      "component": {
        "type": "library",
        "name": "acme-library",
        "version": "1.0.0",
        "hashes": [
          {
            "alg": "SHA-256",
            "content": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
          }
        ]
      }
    },
    "components": []
  }
}
```

## Changelog and Migrations

Use a major-version predicate URI for CycloneDX 1 documents. Producers
migrating from an earlier CycloneDX predicate URI must issue new
attestations with `https://cyclonedx.org/bom/v1` and preserve the embedded
BOM's `specVersion`.

[Attestation]: ../README.md
[CycloneDX standard]: https://cyclonedx.org/specification/overview
[CycloneDX Capabilities]: https://cyclonedx.org/capabilities/
[CycloneDX Specification]: https://cyclonedx.org/specification/overview/
[CycloneDX BOM generation tool]: https://cyclonedx.org/tool-center
