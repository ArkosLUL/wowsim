"""python -B -m unittest tools/rankings/compare_test.py"""
import sys
import unittest
from pathlib import Path

sys.dont_write_bytecode = True
sys.path.insert(0, str(Path(__file__).resolve().parent))
import compare  # noqa: E402


def rankings(stats_by_key, iterations=10000):
    """One phase, one 180 s fight; a value is dps, or (dps, stdev)."""
    def stats(v):
        dps, stdev = v if isinstance(v, tuple) else (v, 1000)
        return {'dps': dps, 'stdev': stdev}
    return {'sim_commit': 'abc', 'generated_at': '2026-11-03T00:00:00Z', 'catalog_date': '2026-10-14',
            'iterations': iterations, 'seed': 1, 'fights': [180],
            'builds': [{'key': k, 'name': k.title(), 'phases': [{'phase': 1, 'fights': {'180': stats(v)}}]}
                       for k, v in stats_by_key.items()]}


def cell(base, new):
    return compare.changes(base, new)[1, 180]


class CompareTest(unittest.TestCase):
    def test_noise_mark_needs_three_standard_errors(self):
        # stdev 1000 over 10000 iterations: 10 DPS per run, about 14.1 for the difference
        base = rankings({'a': 10000, 'b': 10000})
        diff = cell(base, rankings({'a': 10043, 'b': 10042}))
        self.assertTrue(diff['a'].significant)
        self.assertFalse(diff['b'].significant)
        self.assertFalse(cell(base, base)['a'].significant)

    def test_rank_pct_and_tier_follow_the_new_top(self):
        diff = cell(rankings({'a': 1000, 'b': 960}), rankings({'a': 1000, 'b': 1100}))
        self.assertEqual((diff['b'].old.rank, diff['b'].new.rank), (2, 1))
        self.assertEqual((diff['a'].old.pct, diff['a'].new.pct), (1000, 909))
        self.assertEqual(compare.tiers(diff['a']), 'S>A')
        self.assertEqual(compare.tiers(diff['b']), '  S')
        self.assertAlmostEqual(diff['b'].dps_pct, 100 * 140 / 960)

    def test_new_and_gone_builds(self):
        diff = cell(rankings({'a': 1000, 'old': 900}), rankings({'a': 1000, 'fresh': 800}))
        self.assertIsNone(diff['old'].new)
        self.assertIsNone(diff['fresh'].old)
        lines = compare.report(rankings({'a': 1000, 'old': 900}), rankings({'a': 1000, 'fresh': 800}), [180], True)
        self.assertIn('new', next(line for line in lines if line.startswith('Fresh')))
        self.assertIn('gone', next(line for line in lines if line.startswith('Old')))

    def test_zero_dps_and_ties(self):
        diff = cell(rankings({'a': 1000, 'b': 0}), rankings({'a': 1000, 'b': 500, 'c': 1000}))
        self.assertEqual(diff['b'].dps_pct, float('inf'))
        self.assertEqual(cell(rankings({'b': 0}), rankings({'b': 0}))['b'].dps_pct, 0.0)
        self.assertEqual((diff['a'].new.rank, diff['c'].new.rank), (1, 2))

    def test_report_lists_tier_changes_and_a_catalog_change(self):
        new = rankings({'a': 1000, 'b': 800}, iterations=500)
        self.assertNotIn('note: the catalog dates differ, so the BiS gear changed too',
                         compare.report(rankings({'a': 1000, 'b': 960}), new, [180]))
        new['catalog_date'] = '2026-11-01'
        lines = compare.report(rankings({'a': 1000, 'b': 960}), new, [180])
        self.assertIn('note: the catalog dates differ, so the BiS gear changed too', lines)
        self.assertIn('Tier changes: 1', lines)
        self.assertIn('  P1 180 s B: S > C (96.0% > 80.0% of top)', lines)


if __name__ == '__main__':
    unittest.main()
