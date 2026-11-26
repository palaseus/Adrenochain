#!/usr/bin/env python3
"""Compare canonical header timestamps with sampled changes in live canonical tips."""
import argparse
import collections
import csv
import importlib.util
import json
from pathlib import Path

from simulate import describe

ROOT = Path(__file__).resolve().parents[2]
spec = importlib.util.spec_from_file_location('endurance', ROOT / 'scripts/analyze-endurance.py')
endurance = importlib.util.module_from_spec(spec)
spec.loader.exec_module(endurance)


def observations(rows):
    gaps, height_gaps, tip_gaps = [], [], []
    height_jumps = collections.Counter()
    last_advance = last_tip = rows[0]
    for previous, row in zip(rows, rows[1:]):
        gaps.append(row['mono'] - previous['mono'])
        step = row['height0'] - previous['height0']
        if step:
            height_jumps[step] += 1
        if step > 0:
            height_gaps.append(row['mono'] - last_advance['mono'])
            last_advance = row
        if row['tip0'] != previous['tip0']:
            tip_gaps.append(dict(seconds=row['mono'] - last_tip['mono'], from_height=last_tip['height0'],
                                 to_height=row['height0'], end_wall=row['wall']))
            last_tip = row
    return dict(sample_spacing=describe(gaps), upward_height_update_gaps=describe(height_gaps),
                any_tip_update_gaps=describe([event['seconds'] for event in tip_gaps]),
                height_steps=height_jumps, longest_tip_gap=max(tip_gaps, key=lambda event: event['seconds']),
                no_update_before_last_sample=rows[-1]['mono'] - last_tip['mono'])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('run', type=Path)
    args = parser.parse_args()
    network = 'f63e8a72241547e49292cf64d4181baaf9c6091fad7592930747bbb26aef920e'
    state, _, chain, _, _, epochs = endurance.replay(args.run / 'n0', network)
    header_gaps, assigned_seconds = [], collections.Counter()
    for height, (_, block) in enumerate(chain[2:], 2):
        parent = chain[height - 1][1]['Header']
        current = block['Header']
        gap = int(endurance.stamp(current['Timestamp']) - endurance.stamp(parent['Timestamp']))
        header_gaps.append(gap)
        assigned_seconds[current['Difficulty']] += gap
    index = header_gaps.index(max(header_gaps))
    headers = [block['Header'] for _, block in chain[index:index + 3]]
    with (args.run / 'metrics.csv').open(newline='') as stream:
        rows = list(csv.DictReader(stream))
    for row in rows:
        for key in ('mono', 'height0'):
            row[key] = int(row[key])
    result = dict(blocks=len(chain), tip=state['tip'], header_intervals_excluding_genesis=describe(header_gaps),
                  genesis_to_first_seconds=int(endurance.stamp(chain[1][1]['Header']['Timestamp']) -
                                               endurance.stamp(chain[0][1]['Header']['Timestamp'])),
                  same_second_count=header_gaps.count(0), retarget_epochs=len(epochs),
                  retarget_shifts=collections.Counter(event['shift'] for event in epochs),
                  seconds_assigned_to_later_header_difficulty=assigned_seconds,
                  longest_header_gap_context=[{key: h[key] for key in ('Height', 'Difficulty', 'Timestamp')} for h in headers],
                  sampled=observations(rows), direct_solve_times='NOT_INSTRUMENTED')
    print(json.dumps(result, indent=2))


if __name__ == '__main__':
    main()
