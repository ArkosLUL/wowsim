"""Compares two DPS rankings runs, cell by cell (content phase and fight length).

    python tools/rankings/compare.py [--base REV|FILE] [--rankings FILE] [--fights 180,300] [--detail]
    python -B -m unittest tools/rankings/compare_test.py

--base is a rankings.json, or a git revision whose committed assets/rankings/rankings.json is read
(default HEAD), so right after merge.py it shows what the new run changed. --rankings defaults to the
working copy's file.

The overview has one table per fight: each build's DPS change per phase, marked * when it's beyond noise
(3 standard errors of the difference, from each run's stdev and iterations), and its tier, old>new when it
moved. --detail adds each cell's ranking: rank and its change, DPS, % of top and tier, old and new.
"""
import argparse
import json
import math
import subprocess
import sys
from pathlib import Path
from typing import NamedTuple

sys.dont_write_bytecode = True
sys.path.insert(0, str(Path(__file__).resolve().parent))
from balance_check import DEST, PHASES, REPO, tenths, tier  # noqa: E402

SIGMA = 3


class Standing(NamedTuple):
    dps: float
    se: float  # standard error of the mean DPS
    rank: int
    pct: int  # % of the cell's top, in tenths


class Change(NamedTuple):
    old: Standing | None
    new: Standing | None

    @property
    def dps_pct(self):
        if self.old.dps:
            return 100 * (self.new.dps - self.old.dps) / self.old.dps
        return math.inf if self.new.dps else 0.0

    @property
    def significant(self):
        diff = self.new.dps - self.old.dps
        return diff != 0 and abs(diff) >= SIGMA * math.hypot(self.old.se, self.new.se)


def load(spec):
    path = Path(spec)
    if path.is_file():
        return json.loads(path.read_text(encoding='utf-8'))
    rel = DEST.relative_to(REPO).as_posix()
    git = subprocess.run(['git', 'show', f'{spec}:{rel}'], cwd=REPO, capture_output=True, encoding='utf-8')
    if git.returncode:
        raise SystemExit(f'{spec}: no such file, and git show failed: {git.stderr.strip()}')
    return json.loads(git.stdout)


def standings(rankings):
    """{(phase, fight): {build key: Standing}}"""
    rows = {}
    names = {b['key']: b['name'] for b in rankings['builds']}
    for b in rankings['builds']:
        for p in b['phases']:
            for f, stats in p['fights'].items():
                rows.setdefault((p['phase'], int(f)), {})[b['key']] = stats
    n = rankings['iterations']
    out = {}
    for cell, row in rows.items():
        order = sorted(row, key=lambda k: (-row[k]['dps'], names[k]))
        top = row[order[0]]['dps']
        out[cell] = {k: Standing(row[k]['dps'], row[k]['stdev'] / math.sqrt(n), i + 1, tenths(row[k]['dps'], top))
                     for i, k in enumerate(order)}
    return out


def changes(base, new):
    """{(phase, fight): {build key: Change}}, over every cell and build in either run."""
    old_s, new_s = standings(base), standings(new)
    return {cell: {k: Change(old_s.get(cell, {}).get(k), new_s.get(cell, {}).get(k))
                   for k in {*old_s.get(cell, {}), *new_s.get(cell, {})}}
            for cell in {*old_s, *new_s}}


def tiers(c):
    old, new = tier(c.old.pct), tier(c.new.pct)
    return f'  {new}' if old == new else f'{old}>{new}'


def overview_cell(c):
    if c is None:
        return '--'.center(11)
    if c.old is None:
        return f'{"new":>7}  {tier(c.new.pct):>2}'
    if c.new is None:
        return f'{"gone":>7}'.ljust(11)
    return f'{c.dps_pct:+6.1f}%{"*" if c.significant else " "}{tiers(c):>3}'


def meta(label, r):
    return (f'{label} sim {r["sim_commit"][:9]} at {r["generated_at"][:10]}, catalog {r["catalog_date"]}, '
            f'{r["iterations"]} iterations, seed {r["seed"]}')


def report(base, new, fights, detail=False):
    diff = changes(base, new)
    names = {b['key']: b['name'] for b in (*base['builds'], *new['builds'])}
    width = max(map(len, names.values()), default=5)
    lines = [meta('base:', base), meta('new: ', new)]
    if base['catalog_date'] != new['catalog_date']:
        lines.append('note: the catalog dates differ, so the BiS gear changed too')

    for f in fights:
        lines += ['', f'{f} s: DPS change, * beyond noise; tier, old>new when it moved',
                  'Build'.ljust(width) + ' | ' + ' | '.join(f'P{p}'.center(11) for p in PHASES)]
        for key in sorted(names, key=names.get):
            lines.append(names[key].ljust(width) + ' | ' +
                         ' | '.join(overview_cell(diff.get((p, f), {}).get(key)) for p in PHASES))

    moved = [(f, p, key, c) for f in fights for p in PHASES
             for key, c in sorted(diff.get((p, f), {}).items(), key=lambda kc: names[kc[0]])
             if c.old and c.new and tier(c.old.pct) != tier(c.new.pct)]
    lines += ['', f'Tier changes: {len(moved)}']
    lines += [f'  P{p} {f} s {names[key]}: {tier(c.old.pct)} > {tier(c.new.pct)} '
              f'({c.old.pct / 10}% > {c.new.pct / 10}% of top)' for f, p, key, c in moved]

    if detail:
        for f in fights:
            for p in PHASES:
                cell = diff.get((p, f), {})
                if not cell:
                    continue
                lines += ['', f'P{p} {f} s', 'Rank    ' + 'Build'.ljust(width)
                          + f'{"Old DPS":>11}{"New DPS":>11}{"Change":>8} {"% of top":>12}{"Tier":>6}']
                for key, c in sorted(cell.items(), key=lambda kc: (kc[1].new is None, (kc[1].new or kc[1].old).rank)):
                    lines.append(detail_line(names[key], width, c))
    return lines


def detail_line(name, width, c):
    if c.new is None:
        return '  --    ' + name.ljust(width) + f'{c.old.dps:11,.0f}{"gone":>11}'
    if c.old is None:
        return (f'{c.new.rank:>4}    ' + name.ljust(width) + f'{"new":>11}{c.new.dps:11,.0f}' + ' ' * 16
                + f'{c.new.pct / 10:5.1f}{tier(c.new.pct):>6}')
    moved = c.old.rank - c.new.rank
    rank = f'{c.new.rank:>4} ' + (f'{moved:+d}' if moved else '').ljust(3)
    return (rank + name.ljust(width) + f'{c.old.dps:11,.0f}{c.new.dps:11,.0f}'
            + f'{c.dps_pct:+7.1f}%{"*" if c.significant else " "}'
            + f'{c.old.pct / 10:6.1f}>{c.new.pct / 10:5.1f}{tiers(c):>6}')


def main():
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument('--base', default='HEAD', help='a rankings.json or a git revision (default HEAD)')
    parser.add_argument('--rankings', default=str(DEST), help='the new run (default the working copy file)')
    parser.add_argument('--fights', help='comma-separated lengths in seconds (default every length in either run)')
    parser.add_argument('--detail', action='store_true', help="also print each cell's ranking")
    args = parser.parse_args()

    base, new = load(args.base), load(args.rankings)
    fights = [int(f) for f in args.fights.split(',')] if args.fights else sorted({f for _, f in changes(base, new)})
    print('\n'.join(line.rstrip() for line in report(base, new, fights, args.detail)))


if __name__ == '__main__':
    main()
