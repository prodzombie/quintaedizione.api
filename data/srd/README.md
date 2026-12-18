# SRD data

The English JSON files are based on [5e-bits/5e-srd-api at revision
`75565106d205109da2e37d3a173f27946b15e75f`](https://github.com/5e-bits/5e-srd-api/tree/75565106d205109da2e37d3a173f27946b15e75f/packages/5e-database).

| Local directory | Upstream directory |
| --- | --- |
| `5e/en/` | `packages/5e-database/src/2014/en/` |
| `5.5e/en/` | `packages/5e-database/src/2024/en/` |

The upstream database package includes an [MIT license](LICENSE.5e-database.md).

## SRD attribution

This work includes material from the [System Reference Document 5.1
(SRD 5.1)](https://media.wizards.com/2023/downloads/dnd/SRD_CC_v5.1.pdf) and
the [System Reference Document 5.2.1
(SRD 5.2.1)](https://www.dndbeyond.com/srd) by Wizards of the Coast LLC.
The SRDs are licensed under the [Creative Commons Attribution 4.0
International License](https://creativecommons.org/licenses/by/4.0/legalcode).
The upstream project converted and organized the source material as JSON.

The 2024 rules glossary supplements the upstream data. Its English and Italian
definitions are adapted from the [English SRD 5.2.1](https://media.dndbeyond.com/compendium-images/srd/5.2/SRD_CC_v5.2.1.pdf)
(pp. 176–191) and the Italian edition (pp. 202–219). The two languages share
identifiers. The 15 conditions keep their existing records in `conditions`.
The other 139 definitions use the `glossary-` prefix under `rules`. Headings,
lists and tables have been converted to Markdown. On English records,
`from_pdf: true` tells the importer to store the SHA-256 of the corresponding
English PDF as the source revision. The marker stays out of the public record.

Named references between rules and conditions use Markdown with the target
record’s source URL. Consumers can resolve those local identifiers without
matching a translated name.

The 23 chapters on playing the game, character creation and the gameplay
toolbox come from the same PDFs (English pp. 5–27 and 192–203, Italian
pp. 5–31 and 220–231). Each chapter keeps its own tables, including the
skill examples for Stealth and Survival translated from the English table.

The 2014 rules on multiclassing, alignment in the multiverse, languages
and gaining inspiration supplement the upstream rules. They adapt the
[English SRD 5.1](https://media.dndbeyond.com/compendium-images/srd/5.1/SRD_CC_v5.1.pdf)
(pp. 56–60) and its Italian edition (pp. 60–65).

The 2024 equipment records for mounts, transport, tack, and daily living
expenses follow the equipment tables and lifestyle descriptions on pp. 100–101
of the English SRD and pp. 113–115 of the Italian SRD. Prices, carrying
capacities, weights and speeds use the units of the corresponding edition.
The seven equipment overviews with multiple variants include prices and
usage rules from pp. 94–99 (English) and 106–112 (Italian).

The 2024 octopus stat block is from pp. 357–358 (English) and 397 (Italian).

The 2014 magic item entries include the magic shield and two stat blocks
from the Deck of Many Things and Figurine of Wondrous Power (English pp. 218,
222 and 242, Italian pp. 270, 277 and 282). They remain with magic items
because the summoned creatures have no fixed challenge rating and the
avatar’s hit points depend on its summoner.

## Italian SRD data

The files in `5.5e/it/` adapt the [Italian SRD 5.2.1](https://media.dndbeyond.com/compendium-images/srd/5.2/IT_SRD_CC_v5.2.1.pdf) to the English JSON structure and identifiers.

Quest'opera include materiale tratto dal System Reference Document 5.2.1 ("SRD 5.2.1") di Wizards of the Coast LLC, disponibile all'indirizzo https://www.dndbeyond.com/srd. Il SRD 5.2.1 è concesso in licenza ai sensi della licenza di attribuzione 4.0 Internazionale di Creative Commons, disponibile all'indirizzo https://creativecommons.org/licenses/by/4.0/legalcode.

The files in `5e/it/` adapt the [Italian SRD 5.1](https://media.wizards.com/2023/downloads/dnd/SRD_CC_v5.1_IT.pdf) to the 2014 English JSON structure and identifiers.

Questo lavoro include materiale del System Reference Document 5.1 (“SRD 5.1”) di Wizards of the Coast LLC disponibile al sito https://dnd.wizards.com/it/resources/systems-reference-document. L’SRD 5.1 è concesso in licenza sotto l’Attribuzione 4.0 Internazionale di Creative Commons disponibile al sito https://creativecommons.org/licenses/by/4.0/legalcode.it.
