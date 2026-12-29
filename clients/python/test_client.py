import unittest

from ciromaciel import ApiError, Client


class ClientTest(unittest.TestCase):
    def test_sandbox_answers_every_post(self):
        api = Client(is_sandbox=True)
        for name in ("create_password", "compare_timezones", "create_chart", "create_favicon", "create_background", "create_mindmap", "convert_page_to_markdown", "create_speech", "run_batch"):
            with self.subTest(name):
                self.assertTrue(getattr(api, name)())

    def test_refused_call_says_what_to_do(self):
        with self.assertRaises(ApiError) as caught:
            Client().convert_page_to_markdown()
        self.assertEqual((caught.exception.status, caught.exception.code), (400, "invalid_input"))
        self.assertTrue(caught.exception.resolution)

    def test_keyed_client_reuses_its_token(self):
        api = Client(is_keyed=True)
        api.get_usage()
        token = api._token
        api.get_usage()
        self.assertEqual(api._token, token)


if __name__ == "__main__":
    unittest.main()
