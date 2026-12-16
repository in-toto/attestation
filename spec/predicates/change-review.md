# Predicate type: Change Review

Type URI: https://noru.tech/spec/change-review/v0.1

Version: 0.1

Predicate Name: Change Review

## Purpose

State, for one source change, who reviewed a commit and what they decided.
The reviewer is named in the predicate, so the Statement still says who
reviewed after its signature has been verified and stripped.

The reviewer may be a human or an automated agent. For an agent, an optional
block records what only its tooling knows: the human who directed it, the
model it ran, and the files that shaped its behaviour.

The predicate records one review by one reviewer. It does not aggregate
reviews, and it does not say whether a change had enough of them. That is a
policy decision, made by a consumer over one or more of these Statements.

## Use Cases

-   **Signed reviews.** A reviewer's tooling signs what the reviewer decided
    about a commit. A policy can then require a review that does not rest on
    the forge's word alone.
-   **Reviews that outlive the forge.** A review recorded on a forge is lost
    when a repository moves or the forge's records are no longer available.
    A Statement about the commit travels with it.
-   **Agent reviewers.** An organization may let an agent's approval count
    toward a review requirement, under conditions: who directed the agent,
    and whether the change under review altered the agent's own instructions.
    A forge records neither. The agent block carries both.
-   **Deriving approval sets.** A consumer can build the set of approvers of a
    commit, or of a tree, from the per-review Statements.

Adjacent work:

-   The human-review predicates proposed in
    [#151](https://github.com/in-toto/attestation/pull/151) carried the
    reviewer in the signature. This predicate carries it in the predicate, and
    adds the agent block. Otherwise it covers the same ground.
-   gittuf's `github-pull-request-approval` records the set of approvers of a
    reference update, keyed on the tree. It is an aggregate. It can be derived
    from Statements of this type that carry a tree subject.
-   [`source-review-coverage`](https://github.com/in-toto/attestation/pull/581)
    (proposed) records which reviews cover a source tree. It is also an
    aggregate.
-   The [SLSA Source track](https://slsa.dev/spec/v1.2/source-requirements)
    has the source control system assert that review happened, summarized in
    a Source VSA. This predicate is evidence such a system could consume.
-   AI Change Review
    ([#603](https://github.com/in-toto/attestation/pull/603)) is the proposal
    this predicate generalizes. [Relation to AI Change Review] maps its
    fields.

## Prerequisites

The in-toto Attestation Framework: the
[Statement v1](../v1/statement.md) layer, the
[ResourceDescriptor](../v1/resource_descriptor.md) and
[DigestSet](../v1/digest_set.md) field types, and an envelope for signing.

The predicate applies to changes held in git.

## Model

The predicate belongs to the review step, after a change is authored and
before it is merged. There are three functionaries:

-   **The reviewer**, a human or an agent, examines a commit and reaches a
    decision.
-   **The producer and signer** is the reviewer's tooling: a human reviewer's
    client, an agent's integration, or a forge acting for its users. It emits
    and signs the Statement.
-   **The consumer** verifies the signature, decides whether that signer may
    speak for the named reviewer, and applies its policy.

## Schema

```jsonc
{
  // Standard attestation fields:
  "_type": "https://in-toto.io/Statement/v1",
  "subject": [
    {"name": "<change identifier>", "digest": {"gitCommit": "<reviewed commit>"}},
    // Optional:
    {"name": "<change identifier>", "digest": {"gitTree": "<that commit's tree>"}}
  ],

  // Predicate:
  "predicateType": "https://noru.tech/spec/change-review/v0.1",
  "predicate": {
    "reviewer": {
      "kind": "human | agent",
      "id": "<namespace:account>"
    },
    "decision": "approved | changesRequested | commented",
    "submittedAt": "<RFC 3339>",

    // Optional, for any reviewer:
    "review": { /* ResourceDescriptor */ },
    "reviewedAgainst": [ /* ResourceDescriptor */ ],

    // Optional, agent reviewers only:
    "agent": {
      "name": "<agent>",
      "model": "<model>",
      "operator": {"id": "<namespace:account>"},
      "reviewContext": {
        "owner": "<namespace:name>",
        "readFrom": {"gitCommit": "<commit>"},
        "resources": [ /* ResourceDescriptor */ ]
      }
    }
  }
}
```

### Parsing Rules

The predicate follows the framework's
[standard parsing rules](../v1/README.md#parsing-rules). Consumers MUST ignore
unrecognized fields, and producers MUST NOT add a field that changes the
meaning of a recognized one. A minor version only adds optional fields.

-   **Subject.** Exactly one subject MUST carry a `gitCommit` digest: the
    commit the reviewer examined. At most one further subject MAY carry a
    `gitTree` digest, and it MUST be that commit's tree. A consumer MUST
    reject a Statement with any other subject.
-   **Commit and tree mean different things.** A review is of a change: a
    commit read against the history before it. The tree subject says only
    that the resulting content is the same. A consumer MUST match on the
    commit unless its policy says a tree match is enough. A tree match
    carries a review across a rebase or squash that leaves the content
    unchanged; it does not show that the difference reviewed is the same.
-   **The reviewer is a claim until the signer is checked.** A consumer MUST
    decide, from its own configuration, which verified signers may speak for
    which `reviewer.id`. A Statement whose signer may not speak for its
    reviewer yields no review.
-   **A system of record wins.** Where a forge or other system records
    reviews for the change, a consumer SHOULD match the Statement to a
    recorded review on the reviewer, the commit and the decision. A Statement
    that matches none SHOULD NOT count as an approval. A profile of this
    predicate MAY require the match.
-   **Later decisions replace earlier ones.** For one reviewer and one commit,
    the Statement with the latest `submittedAt` among those whose decision is
    `approved` or `changesRequested` is the reviewer's decision. `commented`
    replaces neither.
-   **The agent block follows the reviewer's kind.** `agent` MUST be absent
    when `reviewer.kind` is `human`. A consumer MUST reject a Statement that
    breaks this rule.
-   **Absent means unknown.** An absent `operator`, `reviewContext` or
    `reviewedAgainst` says nothing. In particular, an absent `reviewContext`
    does not say that the agent loaded no instructions.
-   **Review context is compared against the base.** See
    [Review context](#review-context).
-   **Timestamps** are RFC 3339 with timezone `Z`.

### Fields

`reviewer.kind` _string, required_

`human` or `agent`.

`reviewer.id` _string, required_

The account that made the review, as `namespace:account`, for example
`github:alice`. The namespace names the system that issued the account.

`decision` _string, required_

`approved`, `changesRequested` or `commented`.

`submittedAt` _Timestamp, required_

When the reviewer submitted the decision, as the producer recorded it.

`review` _ResourceDescriptor, optional_

The review as recorded elsewhere, for example the `uri` of the review on a
forge.

`reviewedAgainst` _array of ResourceDescriptor, optional_

What the change was checked against: a ticket, a requirements document, a
policy. Each entry SHOULD carry a `uri` and a `digest`. These say what the
change was meant to do. They are separate from the review context, which says
how the reviewer was told to behave, and they are often held outside the
repository.

`agent.name` _string, optional_

The reviewing agent, named by tool.

`agent.model` _string, optional_

The model the agent ran.

`agent.operator.id` _string, optional_

The human who directed the agent, as `namespace:account`. This is the
principal the agent acted for. It is distinct from `reviewer.id`, which is
the agent's own account.

`agent.reviewContext.resources` _array of ResourceDescriptor, optional_

One entry for each file that shaped the agent's behaviour: instruction files,
skills, hooks, tool and server configuration. For a file in the repository,
`name` is its path from the repository root and `digest` carries `gitBlob`,
`sha256` or both. For anything else, the entry carries a `uri` and a
`digest`.

`agent.reviewContext.readFrom` _DigestSet, optional_

The `gitCommit` the repository entries were read from.

`agent.reviewContext.owner` _string, optional_

The human or team accountable for the review context, as `namespace:name`.

### Review context

An agent usually loads its instructions from the checkout it is working in.
A change can therefore rewrite the instructions of the agent that reviews it.

A consumer that counts an agent's approval SHOULD check each repository entry
in `reviewContext.resources` against the file at the same path in the
change's base commit, as the consumer itself determines the base. An entry
that differs, or a path that is absent from the base, means the agent ran
under context the base does not hold. The approval SHOULD NOT count unless a
human approved the change to that file.

The check needs only the base commit and the Statement. With a `gitBlob`
digest the consumer compares object names and hashes nothing.

A `readFrom` equal to the base commit is the expected value for a reviewer
that takes its context from trusted history. A `readFrom` equal to the
reviewed commit means the agent read context the change could have written.

Entries outside the repository cannot be checked this way. A consumer can
compare them with values it already trusts, or rely on `owner`.

## Security Considerations

-   **The Statement is the tooling's claim.** The operator and the review
    context are stated by the reviewer's tooling. A dishonest or compromised
    producer can name another operator or leave a file out of the list. The
    list says what an honest producer loaded. It does not prove that nothing
    else was loaded. Consumers limit this by trusting only specific signers
    for specific reviewers.
-   **A signed review is not an approval.** Whether a review counts is the
    consumer's decision. A consumer with a system of record should not let a
    Statement create an approval that system never showed.
-   **A review is of a commit.** A later commit on the same change is not
    covered, unless the consumer's policy accepts a tree match and the tree is
    unchanged.

## Privacy Considerations

The predicate names reviewers and the humans who direct reviewing agents,
with timestamps. That is activity data about people. An entry in a public
transparency log is permanent. For private repositories, keep the
attestations in a store with the same access as the repository.

## Example

An agent, running as `github:acme-review[bot]` and directed by
`github:carol`, approved a commit. It read two context files from the base
commit and checked the change against a ticket:

```json
{
  "_type": "https://in-toto.io/Statement/v1",
  "subject": [
    {
      "name": "github:acme/api:pr:421",
      "digest": {
        "gitCommit": "7c4a8d09ca3762af61e59520943dc26494f8941b"
      }
    },
    {
      "name": "github:acme/api:pr:421",
      "digest": {
        "gitTree": "5b0d3a5f2f1b0c9a7e7b1d3c4e5f60718293a4b5"
      }
    }
  ],
  "predicateType": "https://noru.tech/spec/change-review/v0.1",
  "predicate": {
    "reviewer": {
      "kind": "agent",
      "id": "github:acme-review[bot]"
    },
    "decision": "approved",
    "submittedAt": "2026-08-02T12:00:00Z",
    "review": {
      "uri": "https://github.com/acme/api/pull/421#pullrequestreview-3141592653"
    },
    "reviewedAgainst": [
      {
        "uri": "https://tracker.example.com/browse/API-77",
        "digest": {
          "sha256": "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"
        }
      }
    ],
    "agent": {
      "name": "acme-review",
      "model": "example-model-1",
      "operator": {
        "id": "github:carol"
      },
      "reviewContext": {
        "owner": "github:acme/security-team",
        "readFrom": {
          "gitCommit": "1f3870be274f6c49b3e31a0c6728957f1c2d4e5a"
        },
        "resources": [
          {
            "name": "AGENTS.md",
            "digest": {
              "gitBlob": "e69de29bb2d1d6434b8b29ae775ad8c2e48c5391"
            }
          },
          {
            "name": ".mcp.json",
            "digest": {
              "gitBlob": "0a1b2c3d4e5f60718293a4b5c6d7e8f901234567"
            }
          }
        ]
      }
    }
  }
}
```

A human review needs only the core:

```json
{
  "_type": "https://in-toto.io/Statement/v1",
  "subject": [
    {
      "name": "github:acme/api:pr:421",
      "digest": {
        "gitCommit": "7c4a8d09ca3762af61e59520943dc26494f8941b"
      }
    }
  ],
  "predicateType": "https://noru.tech/spec/change-review/v0.1",
  "predicate": {
    "reviewer": {
      "kind": "human",
      "id": "github:alice"
    },
    "decision": "approved",
    "submittedAt": "2026-08-02T13:30:00Z"
  }
}
```

## Relation to AI Change Review

[AI Change Review](https://github.com/in-toto/attestation/pull/603) becomes a
profile of this predicate. The profile adds two requirements: a consumer MUST
match the Statement to a review the forge recorded, and MUST reject
unrecognized fields. Its fields map as follows:

| AI Change Review | Change Review |
| --- | --- |
| `reviewer.kind`, `reviewer.id` | The same. |
| `reviewer.agent` | `agent.name` |
| `decision` | The same, in lowerCamelCase. |
| `change.head_commit` | The `gitCommit` subject. |
| `submitted_at` | `submittedAt` |
| `operator.id` | `agent.operator.id` |
| `instructions.owner` | `agent.reviewContext.owner` |
| `instructions.digest` | `agent.reviewContext.resources`, one entry per file. |
| `model` | `agent.model` |
| `session` | Not carried. |

## Not in this version

-   **Findings.** A review often produces findings as well as a decision. They
    bring severity, location and method with them, and they overlap with
    existing result formats. They are left for a later version. If they are
    added, each finding should say how it was reached: computed from the
    change and its records, judged by a model, or reported by the reviewer.
-   **Protobuf definition and language bindings.** They follow once the
    schema is agreed.
-   **Test vectors.** None exist yet for this type.

## Changelog and Migrations

-   **0.1.** Initial version.

[Relation to AI Change Review]: #relation-to-ai-change-review
