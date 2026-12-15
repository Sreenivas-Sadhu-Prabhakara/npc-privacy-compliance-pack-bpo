# NPC Privacy Compliance Pack for BPO

A free, single-binary **record-keeping and preparation aid** for a small Philippine BPO under the Data Privacy Act of 2012: records of processing activities, a registration triage, a Data Protection Officer appointment pack, a privacy-manual generator, and an **append-only personal data breach register** with the 72-hour clock running on it.

It runs on your own machine, serves a small web interface from the binary itself, and stores everything in one local JSON file. Nothing leaves your machine.

> **This is a record-keeping and preparation aid. It is not legal advice.**
> It does not make anyone compliant, certified or registered. It files nothing with the National
> Privacy Commission, it notifies nobody, and it is connected to no government system. It knows only
> what you type into it. Confirm every citation, threshold and deadline with the Commission and with
> counsel before you act on anything here.

Part of **[Open MSME](https://sreenivas-sadhu-prabhakara.github.io/openmsme/)** — free, open-source tools for micro and small businesses in India and the Philippines.

## What it does

A BPO is paid to hold other people's personal data. Under the Act that usually makes it a **personal information processor**, with duties it cannot sign away: a Data Protection Officer, records of processing, security measures, and seventy-two hours to notify a breach. The pack keeps four things in one place.

- **Records of processing activities.** What the business does with personal data: the role it acts in, the categories of data subject, the categories of personal data with their sensitivity, the ground relied on, the recipients, the offshore transfers, the retention and the security measures. Everything else is generated from these.
- **A registration triage.** Which of the named criteria for registration with the Commission are met on your own figures — and a plain *cannot be answered yet* when a figure is missing. It never guesses a headcount or a count of individuals.
- **A Data Protection Officer pack.** The DPO's details, where the designation is written down, where the contact details are published, the Compliance Officers for Privacy at other sites, and a checklist whose every line says whether it is fixed by law, set out in NPC guidance, or this tool's own suggestion.
- **A 72-hour breach runbook** on an append-only register, with drills, a notification draft, and the annual security incident report summarised from the year.

### The register is append-only, and that is the point

A breach register that can be rewritten after the fact is evidence of nothing, and the one thing a regulator asks about a breach is what you knew and when.

- An entry **cannot be edited or deleted** — there is no route in the API and no button in the interface.
- An entry's **reference and the time it was written come from the machine's clock**, never from the form. Whatever the request says about either is discarded, so a caller cannot back-date an entry to look as though it was written on the night.
- The **time you knew** is a stated fact kept beside the **time you wrote it down**, and the gap is computed and shown on every entry — *this entry was written 46 hours after the stated time of discovery*. A late record is a fact about the register, and the register says so.
- A mistake is put right by **appending a correction** that names the entry it corrects. Both stay visible; a second correction of the same entry is refused so the chain stays readable.
- An event cannot be dated **in the future**, or **before the breach was discovered**.
- **No import touches the register.** The records of processing load from a CSV and can be replaced wholesale; the register is exported only.

### The 72 hours, worked

```
PDB-2026-001  Agent laptop taken from a car
  knew          2026-03-02T08:00:00+08:00
  72 hours      2026-03-05T08:00:00+08:00     41 h 12 min left
  entry written 2026-03-02T08:48:00+08:00     48 min after discovery

  three conditions   RA 10173 s. 20(f); IRR Rule IX s. 38; NPC Circular 16-03
    sensitive personal information involved .......... yes
    may have been acquired by an unauthorised person . yes
    real risk of serious harm ........................ yes
  -> All three concur. The Commission and the affected data subjects must be
     notified within 72 hours of knowledge.

  140 affected data subjects - NPC Circular 16-03 allows NO DELAY in
  notification where the breach involves at least 100 data subjects.

  o contain the breach and secure the system
  o assess, and write down the reasoning on serious harm
  o notify the Commission             due 2026-03-05T08:00:00+08:00
  o notify the affected data subjects due 2026-03-05T08:00:00+08:00
  o submit the full report            due 2026-03-07T08:00:00+08:00
  o carry into the annual security incident report for 2026
```

The condition answers are **yes, no and unknown**. Three values rather than two is deliberate: in the first hours the honest answer to "was it acquired by an unauthorised person?" is usually that nobody knows, and a register that forces a yes or a no at that point records a guess as a finding. **The clock runs through unknown** — the Commission is to be notified on the information available even where the full extent is not yet known. A definite *no* to any one condition settles it, and the incident still belongs in the register and in the annual report.

### Sensitive personal information decides the ground

Section 12 lists the grounds for processing personal information. **Section 13 opens with a prohibition** and then lists the only cases in which sensitive personal information may be processed. A record that holds sensitive personal information and cites a section 12 ground has cited the wrong provision, and the tool **refuses to save it**, naming the section.

That makes the classification the load-bearing fact in the pack, and it is the one small employers get wrong. **Section 3(l)(3)** makes information issued by a government agency and peculiar to an individual sensitive — *including social security numbers, licences and tax returns*. An ordinary Philippine payroll file holds SSS, PhilHealth, Pag-IBIG and TIN numbers, so that file is full of sensitive personal information, and a great many packs record it as ordinary.

The tool ships the categories a small BPO actually holds, each mapped to the limb of section 3(l) it falls under with the reason stated, and compares them against what you ticked, **in both directions** — as a question, never as a ruling. Your classification is what is recorded.

## Who it's for

Micro and small **BPOs**, **virtual assistant agencies** and back-office teams in the **Philippines** handling a client's personal data: twenty seats in Cebu, a dozen VAs working for a US clinic, a forty-person collections floor. The operators without a compliance department, where the person who would be the Data Protection Officer also runs the operation.

It is just as useful below the registration thresholds. Being under 250 employees and under 1,000 individuals with sensitive personal information removes the **registration** duty and nothing else: the DPO, the records of processing, the security measures and the breach duties all still apply, and a controller or processor not covered by mandatory registration files a sworn declaration instead.

## The named rules it implements

| Rule the tool implements | Instrument |
| --- | --- |
| The Commission and the affected data subjects are notified within **72 hours** of knowledge of, or reasonable belief in, a personal data breach requiring notification | IRR of RA 10173, **Rule IX, s. 38**; **NPC Circular 16-03** (Personal Data Breach Management) |
| Notification is mandatory where **all three** concur: sensitive personal information or information that may enable identity fraud is involved; there is reason to believe it may have been acquired by an unauthorised person; and the acquisition is likely to give rise to a real risk of serious harm | **RA 10173, s. 20(f)**; IRR Rule IX s. 38; NPC Circular 16-03 |
| The Commission is notified on the information available even where the full extent of the breach is not yet known | NPC Circular 16-03 |
| **No delay** in notification where the breach involves at least **100 data subjects**, or where disclosure of sensitive personal information will harm a data subject | NPC Circular 16-03 |
| A **full report** follows within **five days** unless the Commission allows more time | NPC Circular 16-03 |
| An **annual security incident report** of every security incident and personal data breach in a calendar year, including the ones that required no notification | **NPC Circular 16-03, s. 22** |
| Registration is mandatory for a controller or processor employing at least **250 persons**, or processing sensitive personal information of at least **1,000 individuals** | **NPC Circular No. 2022-04, s. 5** (eff. 11 Jan 2023, superseding NPC Circular 17-01) |
| A system involving **automated decision-making or profiling** is registered in every case; a **newly implemented** system within **20 days** of starting; filing goes through the NPC Registration System; a controller or processor not covered files a **sworn declaration** (Annex 1) | NPC Circular No. 2022-04 |
| Personal information is processed only on a ground in **section 12** | RA 10173, s. 12 |
| Sensitive personal information is **prohibited** except in the cases listed in **section 13** — enforced, not suggested | RA 10173, s. 13 |
| What makes personal data **sensitive**, by limb, with the reason for each shipped category | RA 10173, **s. 3(l)(1)–(4)** |
| Every controller and processor must designate a **Data Protection Officer**; a **Compliance Officer for Privacy** may be designated per branch and reports to the DPO | RA 10173 and its IRR; **NPC Advisory No. 2017-01** (14 March 2017) |
| Organisational, physical and technical **security measures**; minimum requirements for the private sector as well as government | **RA 10173, s. 20**; **NPC Circular No. 2023-06** (repealing NPC Circular 16-01) |
| The **rights of the data subject** the manual must cover | RA 10173, s. 16 |
| **Outsourcing and subcontracting** arrangements | RA 10173, s. 14; IRR Rule VII |
| The **five pillars of compliance**, including the privacy impact assessment | NPC's own framework; **NPC Advisory No. 2017-03** (Guidelines on Privacy Impact Assessments) |

The two registration thresholds are shipped as **editable defaults** rather than fixed numbers, for the reason the registration rules themselves demonstrate: the Commission revises them. NPC Circular No. 2022-04 replaced NPC Circular 17-01 on registration, and NPC Circular No. 2023-06 repealed NPC Circular 16-01 on security, both within a few years of being issued.

## Install and run

One binary, nothing outside the Go standard library. With Go 1.25 or later:

```sh
# build it once, then run the binary anywhere
go build -o npc-privacy-compliance-pack-bpo .
./npc-privacy-compliance-pack-bpo

# or run it straight from the source directory
go run .

# choose a different port or data file
./npc-privacy-compliance-pack-bpo -addr 127.0.0.1:8137 -data ~/privacy/pack.json
```

Then open <http://127.0.0.1:8080/>.

| Flag | Default | Meaning |
| --- | --- | --- |
| `-addr` | `127.0.0.1:8080` | Address to listen on. Loopback only, so the tool is not reachable from your network. |
| `-data` | `./npc-privacy-compliance-pack-bpo-data.json` | Path to the local data file. |

Run the tests with `go test ./...`. Everything that matters is tested: the 72-hour boundary on both sides, the three-condition truth table, that an appended entry ignores a caller-supplied reference and timestamp, that a correction leaves the original standing, that section 13 is enforced, and that a CSV import cannot touch the register.

Start under **Records of processing** with one of the shipped starting activities — recruitment, payroll, a client support queue, quality monitoring, site access, data subject requests — then edit each to match what your business actually does. They are a starting point you edit or delete, never a finding about your business.

## Where your data is stored, and who can read it

One JSON file, at the path given by `-data`, printed when the tool starts and shown in the interface. It holds your processing records, your Data Protection Officer's details and your whole breach register — **personal data about your staff and your clients' customers**.

It is written with **owner-only permissions** (`0600`), and written atomically — to a temporary file in the same directory, then renamed into place — so an interrupted write cannot corrupt what you already had.

**Owner-only means:** the account that runs the tool can read it, and so can anyone who can become that account or `root` on that machine. So can anyone who takes the disk if the disk is not encrypted, and so can any backup, sync or antivirus tool pointed at that folder. **Nobody else.** Put it on an encrypted volume, keep it out of a shared drive, and back it up by copying that one file somewhere equally private. The file pattern `*-data.json` is in `.gitignore`: it is a real company's records and it never belongs in version control.

**No document is ever uploaded or stored.** The DPO's designation, the client agreements and the breach evidence stay where they are; the pack holds a *reference* to where each is kept, in your own words. There is no document vault here and there is not going to be one.

Nothing else leaves your machine. The interface is embedded in the binary, the tool binds to the loopback address, and it makes **no outbound network call of any kind** — no account, no telemetry, no analytics, no update check, no third-party script or font, and no connection to the Commission or to any other government system.

## Scope and accuracy — what it does NOT do

**It does not make you compliant, certified or registered.** It is a place to keep records and a way to rehearse a breach. It is not legal advice, not a certification, not a filing service, and it submits nothing on your behalf. A pack that looks complete in this tool is a pack that looks complete in this tool.

Four places where it stops short rather than assert something we could not stand behind:

- **No penalty figure, anywhere.** Chapter VIII of RA 10173 creates criminal offences — among them **section 30, concealment of a security breach involving sensitive personal information** — each carrying imprisonment and a fine, and the Commission may impose administrative fines separately. This tool names the offence where it is relevant and **quotes no amount and no term of imprisonment for any of them**. Penalties are a matter for counsel and for the current text of the law.
- **No retention period, for anything.** How long a BPO may keep a client's personal data comes from the contract with that client, from the law the client is subject to, and from the purpose of the processing. There is no national table and this tool ships none — not even in the shipped starting activities, which leave retention deliberately blank.
- **No annual report deadline, and no registration validity period.** NPC Circular 16-03 s. 22 requires the annual report; the Commission has announced the submission date by notice in past years rather than fixing one permanently, so it is a field you fill in, labelled *check current rules*. The same for how long a registration or sworn declaration runs: the tool warns on the date you put in and asserts no period of its own.
- **No determination that you must register, and no sector list.** The registration screen is a **triage** on the figures you gave, reporting which named criterion is met and nothing more. It ships **no list of sectors said to pose a risk to the rights and freedoms of data subjects**, because we could not confirm the current one, and a BPO reading its own industry on an out-of-date list would be relying on something unsourced.

It also does not generate a **privacy impact assessment**, does not keep a **data subject request register**, and does not hold your **client agreements**. A PIA is an assessment of your own systems and risks, and a generated one would be worth nothing.

Confirm every citation, threshold and deadline against the current text of Republic Act No. 10173, its Implementing Rules and Regulations, and the National Privacy Commission's current circulars and advisories — and take advice on the ones that matter to you.

MIT licensed.
