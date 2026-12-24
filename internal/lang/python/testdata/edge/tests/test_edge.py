import unittest

import pytest

from app.calc import add
from tests.base_cases import Mixin


class TestAdd(Mixin, unittest.TestCase):
    def test_add(self):
        self.assertEqual(add(1, 2), 3)

    def test_zero(self):
        self.assertEqual(add(0, 0), 0)

    @unittest.skip("not yet")
    def test_skipped(self):
        pass


class TestOuter:
    class TestInner:
        def test_deep(self):
            assert True


@pytest.mark.parametrize("a,b", [(1, 1), (2, "x y")])
def test_param(a, b):
    assert a


@pytest.mark.xfail
def test_xfail():
    assert False


@pytest.mark.xfail(strict=True)
def test_xpass_strict():
    assert True


@pytest.fixture
def broken_setup():
    raise RuntimeError("setup failed")


def test_setup_error(broken_setup):
    pass


@pytest.fixture
def broken_teardown():
    yield
    raise RuntimeError("teardown failed")


def test_teardown_error(broken_teardown):
    assert True


class TestClassSetup(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        raise RuntimeError("setUpClass failed")

    def test_a(self):
        pass
