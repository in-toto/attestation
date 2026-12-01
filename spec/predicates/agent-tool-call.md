# Predicate type: Agent Tool Call

Type URI: https://in-toto.io/attestation/agent-tool-call/v0.1

Version: 0.1.0

Authors: Abisheak P (@abisheakp197)

## Purpose

This predicate records one governance decision about an action taken at runtime
by an autonomous agent: what was invoked, which principal invoked it, what
authority that principal held, and whether the action was permitted.

The existing predicate set describes artifacts and how they were produced. It
does not describe an agent's action, or the decision that allowed it.

## Use Cases

A verifier that does not operate the agent's system can establish that a given
tool invocation was permitted by a policy the verifier trusts, under a mandate
that names the acting principal. This is the question a counterparty asks before
accepting an agent's output, or a payment an agent initiated.

[Runtime Traces] is the nearest neighbour and does not cover this: it records
events that a monitor observed, with no verdict and no authority behind the
action.

## Prerequisites

Familiarity with the in-toto Attestation Framework and DSSE.

## Model

`invocation` identifies the call and digests its arguments. `principal` names
the acting agent and the key that signed the request. `authority` names the
mandate the principal held. `decision` carries the verdict, the policy applied
and the time it was made. `evidence` anchors the record to a Merkle root so that
a receipt for one decision cannot be presented as the receipt for another.

## Schema

```json
{
  "_type": "https://in-toto.io/Statement/v1",
  "subject": [
    { "name": "<tool artifact>", "digest": { "sha256": "<hex>" } }
  ],
  "predicateType": "https://in-toto.io/attestation/agent-tool-call/v0.1",
  "predicate": {
    "invocation": {
      "id": "<string>",
      "tool": "<string>",
      "argumentsDigest": { "sha256": "<hex>" },
      "capability": "<string>"
    },
    "principal": {
      "id": "<URI>",
      "keyId": "<string>"
    },
    "authority": {
      "mandate": {
        "id": "<string>",
        "digest": { "sha256": "<hex>" }
      }
    },
    "decision": {
      "verdict": "allow | deny | abstain",
      "decisionId": "<string>",
      "decidedAt": "<RFC 3339 timestamp>",
      "policy": {
        "id": "<string>",
        "digest": { "sha256": "<hex>" }
      }
    },
    "evidence": {
      "merkleRoot": "sha256:<hex>",
      "leafCount": "<integer>",
      "receipt": { "sha256": "<hex>" }
    }
  }
}
```

## Fields

`invocation.id` is unique per call and stable across the record's lifetime.
`invocation.argumentsDigest` is the digest of the canonical argument bytes, not
of a serialisation that depends on key order.

`decision.verdict` is `allow`, `deny` or `abstain`. `abstain` is the answer when
the authority cannot be established, and a verifier MUST NOT treat it as
`allow`.

A `deny` statement is evidence of a correct refusal. It is not evidence that the
call occurred, and a verifier MUST NOT accept it as proof of an effect.

## Questions for review

1. Should this be a new predicate, or a `kind` field on [Runtime Traces]?
2. Is a per-call statement with no `subject` acceptable, or should `subject`
   name the tool artifact as above?
3. DSSE does not fix a signature algorithm, and current tooling verifies ECDSA
   and Ed25519. Is a `keyId` convention the right way to carry ML-DSA-87?

[Runtime Traces]: runtime-trace.md
