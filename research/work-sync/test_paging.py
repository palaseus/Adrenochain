"""Normal-flow synthetic fixture tests. No native chain or network is accessed."""
import hashlib
import unittest

from paging import Entry, Point, locators, receive, serve


def block(height, parent, branch):
    payload = f'{height}:{branch}'.encode()
    identifier = hashlib.sha256(parent + payload).digest()
    return Entry(Point(height, identifier), parent, payload)


class Snapshot:
    def __init__(self, height, prefix=()):
        self.history = list(prefix)
        for i in range(len(prefix), height + 1):
            parent = self.history[-1].point.block_id if i else b''
            self.history.append(block(i, parent, 'right' if prefix else 'left'))
        self.tip = self.history[-1].point

    def at(self, height):
        return self.history[height]


class Store:
    def __init__(self, entries):
        self.entries = {}
        self.work = {}
        self.best = None
        for entry in entries.values():
            self.accept(entry)

    def has(self, point):
        entry = self.entries.get(point.block_id)
        return entry is not None and entry.point == point

    def accept(self, entry):
        height = entry.point.height
        parent_work = 0
        if height:
            parent = self.entries[entry.parent].point
            if parent.height + 1 != height:
                raise ValueError('height')
            parent_work = self.work[parent.block_id]
        if hashlib.sha256(entry.parent + entry.payload).digest() != entry.point.block_id:
            raise ValueError('identifier')
        identifier = entry.point.block_id
        self.entries[identifier] = entry
        self.work[identifier] = parent_work + (4 if entry.payload.endswith(b':right') else 1)
        if self.best is None or self.work[identifier] > self.work[self.best.block_id]:
            self.best = entry.point

    def locator(self, point):
        entries = {}
        while point.height:
            entries[point.height] = point
            point = self.entries[self.entries[point.block_id].parent].point
        entries[0] = point
        return locators(entries[max(entries)], entries.__getitem__)


def synchronize(snapshot, store, cursor, stop_after=None):
    pages = 0
    while cursor != snapshot.tip and pages != stop_after:
        offered = store.locator(cursor)
        page = serve(snapshot, offered)
        previous = cursor
        cursor = receive(store, offered, page)
        if cursor == previous:
            raise AssertionError('no progress')
        pages += 1
    return cursor, pages


class Tests(unittest.TestCase):
    def test_join_at_each_boundary_and_resume(self):
        for height in (9999, 10000, 10001, 10301):
            with self.subTest(height=height):
                snapshot = Snapshot(height)
                genesis = snapshot.at(0)
                store = Store({genesis.point.block_id: genesis})
                cursor, _ = synchronize(snapshot, store, genesis.point, stop_after=3)
                self.assertEqual(cursor.height, 192)
                store = Store(store.entries.copy())  # Synthetic persisted-block reload.
                cursor, pages = synchronize(snapshot, store, cursor)
                self.assertEqual(cursor, snapshot.tip)
                self.assertEqual(store.best, snapshot.tip)
                self.assertEqual(pages + 3, (height + 63) // 64)

    def test_divergence_finds_a_shared_locator(self):
        local = Snapshot(1150)
        remote = Snapshot(1090, local.history[:1001])
        store = Store({entry.point.block_id: entry for entry in local.history})
        cursor, pages = synchronize(remote, store, local.tip)
        self.assertGreater(pages, 1)
        self.assertEqual(cursor, remote.tip)
        self.assertEqual(store.best, remote.tip)


if __name__ == '__main__':
    unittest.main()
