import unittest

from app.calc import add, neg


class TestCalc(unittest.TestCase):
    def test_neg(self):
        self.assertEqual(neg(2), -2)

    def test_add_type(self):
        self.assertIsInstance(add(1, 2), int)

    def test_add_zero(self):
        self.assertEqual(add(0, 0), 0)


def test_neg_zero():
    assert neg(0) == 0
