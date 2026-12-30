# mononym

[![CI](https://github.com/navingamage/mononym/actions/workflows/ci.yml/badge.svg)](https://github.com/navingamage/mononym/actions/workflows/ci.yml)

Finds out which real people your form turns away.

Suharti has one name, and so do many other people in Indonesia. Your form says
"Last name is required", so she cannot register with the clinic. Nora O'Brien
gets "please enter a valid name". Someone aged 104 finds the year list stops at
1930. Nobody on the team sees any of this, because everyone on the team can
fill the form in.

`mononym` fills in your form in a real browser as 34 invented people and
reports what happened to each of them.

```
Turned away

  ✗ Suharti, from Java, whose passport has a single name
      Last name: Please fill out this field.
      stopped by the browser, before anything was sent
    assumed: Everyone has a family name
    → Make the family name optional, or ask for the whole name in one field.

  ✗ Helen Cockburn
      Please choose a different name.
      stopped by the server
    assumed: A word filter can tell a surname from an insult
    → Do not run names through a word filter.

Let in under the wrong details

  ! Nora O'Brien
      typed  Nora O'Brien
      shown  Nora O\'brien
    assumed: Names contain only letters
    → Allow apostrophes. Injection is prevented by parameterised queries, not by
      refusing punctuation.

  Of 33 people, 21 were turned away and 6 were let in under the wrong details.
```

`--html report.html` writes the same thing with a picture of what each person was
left looking at, for the people who decide what the form asks:

![Report listing each person who was turned away, what the form said and a screenshot](docs/report.png)

## Install

```bash
go install github.com/navingamage/mononym/cmd/mononym@latest
```

Or take a ready-made program for macOS, Linux or Windows from
[Releases](https://github.com/navingamage/mononym/releases).

It needs Chrome, Chromium, Edge or Brave to be installed, and nothing else.

## Use

```bash
mononym demo                               # two built-in forms, nothing to set up
mononym fields localhost:3000/register     # how would it fill my form in?
mononym check localhost:3000/register      # submit it as everyone
```

The first person through is Anna Smith of Springfield, who breaks no
American assumptions. What happens to her is what success looks like. Everyone else
differs from her in one respect, so when someone is refused the reason is not in
doubt.

**This really submits the form, once per person.** It refuses any address that
is not on your own machine or network unless you name the host:

```bash
mononym check https://staging.example.org/register --submit-to staging.example.org
```

### A form for another country

```bash
mononym check localhost:3000/register --from GB
```

Anna then lives in Leeds, with a British phone number and postcode, and dates
are typed day first. There are versions for AU, CA, DE, FR, GB, IE and US. If the
form shows how it wants a date written, such as `TT.MM.JJJJ`, that wins. Labels
are recognised in English, Spanish, French, Portuguese, German, Italian and
Dutch.

### A form with several steps

```bash
mononym check localhost:3000/register --steps 3
```

It fills in each step, presses the button that moves forward, and says at which
step each person was stopped.

### People of your own

```bash
mononym check localhost:3000/register --cast ours.json
```

Use this for the customers you know about, or to give the first person details
your test copy will accept, such as a real membership number.
[docs/people.md](docs/people.md) shows the format.

Point it at a test copy. Email addresses end in `example.com`, which is reserved
and delivers nowhere, except for one that ends in `example.photography`.

### When it guesses wrong

```bash
mononym check localhost:3000/register \
  --field given='#fn' --field family='#ln' \   # correct a field
  --success 'Check your email' \               # text that only success shows
  --show http://localhost:3000/profile \       # where the saved name appears
  --only one-name,apostrophe                   # just these two
```

`--cookie session=abc123` gets past a sign-in.

`--show` matters. A name can be accepted and then stored as `O&#39;Brien`, and
that is only visible on a page that displays it.

## In CI

```yaml
- uses: navingamage/mononym@v0.1.0
  with:
    url: http://localhost:3000/register
    args: --allow long-domain
```

Each person turned away is listed on the run and in its summary. Start your site
in an earlier step.

`--allow` names the refusals you already know about, so the check can start
today and only fail for new ones. Anywhere else, `check` exits 1 if anyone was
refused or misnamed, and `--json` prints the report for another program.

## The cast

`mononym people` lists everyone and the assumption each one breaks.
`mononym people --json` and `--csv` print them with every field filled in, ready
to use as fixtures in unit tests in any language.

They cover single names, apostrophes (straight and curly), hyphens, spaces,
particles, inner capitals, accents, Vietnamese, Hawaiian, Chinese, Hindi,
Turkish and Arabic names, one-letter and very long names, surnames that trip null checks and word
filters, addresses with no postcode, no house number or only a PO box, foreign and missing
phone numbers, the very old, leap days, and email addresses that strict patterns
reject.

All of them are invented. [docs/people.md](docs/people.md) says how to add one.

## What it cannot tell you

- **It cannot get past a CAPTCHA or an email confirmation.** Turn those off in
  the copy you test.
- **A form that says nothing looks like a form that worked.** If the page is the
  same before and after, `mononym` stops and asks for `--success`.
- **Being let in is not the same as being well served.** A letter may still be
  printed with boxes where the characters should be.

## How it works

```
detect    autocomplete, then label, then field name  ─▶  what each input wants
fill      real key input, so length limits and scripts that watch typing apply
submit    a fresh browser context each, four at a time
judge     same path, same questions left, no new errors as Anna Smith?
compare   what sits where her name was, against what this person typed
```

## Development

```bash
make test    # everything, against real Chrome
make lint    # gofmt and go vet
make demo    # build, then run both demo forms
```

[CONTRIBUTING.md](CONTRIBUTING.md) shows where things are and how to add a
person, a country or a language.

## Licence

MIT.
