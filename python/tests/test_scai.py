"""
Tests for in-toto attestation SCAI predicate protos.
"""

import unittest

import google.protobuf.json_format as pb_json

import in_toto_attestation.predicates.scai.v0.scai_pb2 as scaipb
from in_toto_attestation.predicates.scai.v0.scai import (
    AttributeAssertion,
    AttributeReport,
)


class TestSCAI(unittest.TestCase):
    def test_attribute_report_copy_from_pb(self):
        raw = '{"attributes":[{"attribute":"theAttr"}]}'
        pb = pb_json.Parse(raw, scaipb.AttributeReport())

        report = AttributeReport.copy_from_pb(pb)
        report.validate()

        self.assertEqual(
            report.pb.SerializeToString(deterministic=True),
            pb.SerializeToString(deterministic=True),
        )

    def test_attribute_report_copy_from_pb_is_independent_copy(self):
        pb = scaipb.AttributeReport()
        pb.attributes.append(AttributeAssertion("orig").pb)

        report = AttributeReport.copy_from_pb(pb)
        pb.attributes[0].attribute = "mutated"

        self.assertEqual(report.pb.attributes[0].attribute, "orig")

    def test_attribute_report_copy_from_pb_empty_fails_validate(self):
        report = AttributeReport.copy_from_pb(scaipb.AttributeReport())
        with self.assertRaises(ValueError):
            report.validate()
