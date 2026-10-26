"""EG4 for the ingestion classification and auth-claims contracts (D97, D98).

Positive and negative fixtures, plus a v1 compatibility guard that rejects
breaking changes.
"""

import copy
import json
from pathlib import Path

import pytest
from jsonschema import Draft202012Validator
from referencing import Registry, Resource

ROOT = Path("schemas/ingestion")
FILES = {
    "common": ROOT / "classification/v1/common.schema.json",
    "label": ROOT / "classification/v1/label.schema.json",
    "change": ROOT / "classification/v1/label-change.schema.json",
    "event": ROOT / "classification/v1/event-label.schema.json",
    "manage": ROOT / "classification/v1/label-management.schema.json",
    "claims": ROOT / "auth-claims/v1/claims.schema.json",
    "revocation": ROOT / "auth-claims/v1/revocation.schema.json",
}
LOADED = {name: json.loads(path.read_text(encoding="utf-8")) for name, path in FILES.items()}
REGISTRY = Registry().with_resources(
    (schema["$id"], Resource.from_contents(schema)) for schema in LOADED.values()
)

LEVELS = ["public", "internal", "confidential", "restricted", "executive_only"]
U = "11111111-1111-4111-8111-111111111111"
V = "22222222-2222-4222-8222-222222222222"
W = "33333333-3333-4333-8333-333333333333"
NOW = "2026-10-02T12:00:00Z"


def validator(name: str) -> Draft202012Validator:
    return Draft202012Validator(LOADED[name], registry=REGISTRY)


def valid(name: str, instance: dict) -> bool:
    return validator(name).is_valid(instance)


def label(level: str, **extra) -> dict:
    base = {
        "document_id": U, "tenant_id": V, "classification_level": level,
        "department_id": W, "owner_id": U, "label_version": 1,
    }
    if level in ("confidential", "restricted", "executive_only"):
        base["review_date"] = "2027-10-02"
    if level == "executive_only":
        base["eyes_only_ref"] = V
    base.update(extra)
    return base


def claims(**extra) -> dict:
    base = {
        "iss": "auth-service", "sub": U, "tenant_id": V, "actor_type": "user",
        "clearance_level": "confidential", "department_ids": [W],
        "iat": 1000, "exp": 1300, "revocation_epoch": 0,
    }
    base.update(extra)
    return base


@pytest.mark.parametrize("name", sorted(FILES))
def test_every_schema_is_valid_draft_2020_12(name: str) -> None:
    Draft202012Validator.check_schema(LOADED[name])
    assert LOADED[name]["$schema"] == "https://json-schema.org/draft/2020-12/schema"


def test_schema_ids_are_unique() -> None:
    ids = [schema["$id"] for schema in LOADED.values()]
    assert len(ids) == len(set(ids))


def test_level_scale_is_exactly_the_approved_five() -> None:
    assert LOADED["common"]["$defs"]["classificationLevel"]["enum"] == LEVELS


# --- label ---------------------------------------------------------------

@pytest.mark.parametrize("level", LEVELS)
def test_valid_label_for_each_level(level: str) -> None:
    assert valid("label", label(level))


def test_restricted_may_carry_an_eyes_only_list() -> None:
    assert valid("label", label("restricted", eyes_only_ref=V))


@pytest.mark.parametrize("level", ["public", "internal", "confidential"])
def test_eyes_only_list_is_forbidden_below_restricted(level: str) -> None:
    assert not valid("label", label(level, eyes_only_ref=V))


def test_executive_only_requires_an_eyes_only_list() -> None:
    bad = label("executive_only")
    del bad["eyes_only_ref"]
    assert not valid("label", bad)


@pytest.mark.parametrize("level", ["confidential", "restricted", "executive_only"])
def test_review_date_required_from_confidential_up(level: str) -> None:
    bad = label(level)
    del bad["review_date"]
    assert not valid("label", bad)


@pytest.mark.parametrize("missing", ["tenant_id", "classification_level", "department_id", "owner_id"])
def test_label_requires_core_fields(missing: str) -> None:
    bad = label("internal")
    del bad[missing]
    assert not valid("label", bad)


@pytest.mark.parametrize("bad_level", ["secret", "top_secret", "EXECUTIVE_ONLY", "", None, 3])
def test_label_rejects_unknown_levels(bad_level) -> None:
    assert not valid("label", label("internal", classification_level=bad_level))


def test_label_rejects_free_text_department_and_extra_fields() -> None:
    assert not valid("label", label("internal", department_id="finance"))
    assert not valid("label", label("internal", filename="payroll.xlsx"))
    assert not valid("label", label("internal", eyes_only_members=[U]))


# --- label change --------------------------------------------------------

def change(kind: str, **extra) -> dict:
    base = {
        "change_id": U, "document_id": V, "tenant_id": W, "change_type": kind,
        "requested_by": U, "occurred_at": NOW, "label_version": 2,
    }
    base.update(extra)
    return base


def test_valid_change_records() -> None:
    assert valid("change", change("assigned", to_level="internal"))
    assert valid("change", change("raised", from_level="internal", to_level="restricted"))
    assert valid("change", change("lowered", from_level="restricted", to_level="internal", approved_by=V, reason="reviewed"))
    assert valid("change", change("owner_reassigned", reason="owner left"))
    assert valid("change", change("review_recorded", review_decision="keep"))
    assert valid("change", change("eyes_only_changed"))


def test_lowering_needs_an_approver_and_a_reason() -> None:
    base = change("lowered", from_level="restricted", to_level="internal")
    assert not valid("change", base)
    assert not valid("change", {**base, "approved_by": V})
    assert not valid("change", {**base, "reason": "reviewed"})
    assert not valid("change", {**base, "approved_by": V, "reason": ""})


def test_assigned_has_no_from_level_and_unknown_types_fail() -> None:
    assert not valid("change", change("assigned", from_level="internal", to_level="internal"))
    assert not valid("change", change("assigned"))
    assert not valid("change", change("deleted"))
    assert not valid("change", change("review_recorded"))
    assert not valid("change", change("owner_reassigned"))


# --- event label ---------------------------------------------------------

def test_event_label_allows_only_level_and_department() -> None:
    assert valid("event", {"classification_level": "restricted", "department_id": W})


@pytest.mark.parametrize("leak", [
    {"owner_id": U}, {"eyes_only_members": [U]}, {"eyes_only_ref": V},
    {"filename": "x.pdf"}, {"content": "abc"},
])
def test_event_label_rejects_leaks(leak: dict) -> None:
    assert not valid("event", {"classification_level": "restricted", "department_id": W, **leak})


# --- label management ----------------------------------------------------

def test_valid_management_requests() -> None:
    assert valid("manage", {"kind": "label_proposal", "proposed_level": "restricted", "department_id": W, "eyes_only_members": [U, V]})
    assert valid("manage", {"kind": "label_lower_request", "document_id": U, "to_level": "internal", "reason": "stale"})
    assert valid("manage", {"kind": "label_change_approval", "change_id": U, "decision": "approve"})
    assert valid("manage", {"kind": "eyes_only_change", "document_id": U, "add": [V]})
    assert valid("manage", {"kind": "owner_reassign", "document_id": U, "new_owner_id": V, "reason": "left"})


@pytest.mark.parametrize("forbidden", ["tenant_id", "approved_by", "classification_level", "owner_name"])
def test_client_cannot_supply_authoritative_fields(forbidden: str) -> None:
    request = {"kind": "label_proposal", "proposed_level": "internal", "department_id": W, forbidden: U}
    assert not valid("manage", request)


def test_eyes_only_change_rules() -> None:
    assert not valid("manage", {"kind": "eyes_only_change", "document_id": U})
    assert not valid("manage", {"kind": "eyes_only_change", "document_id": U, "add": []})
    assert not valid("manage", {"kind": "eyes_only_change", "document_id": U, "add": [U, U]})
    too_many = [f"{i:08x}-1111-4111-8111-111111111111" for i in range(51)]
    assert not valid("manage", {"kind": "eyes_only_change", "document_id": U, "add": too_many})
    assert valid("manage", {"kind": "eyes_only_change", "document_id": U, "add": too_many[:50]})


def test_lower_request_needs_a_reason_and_unknown_kind_fails() -> None:
    assert not valid("manage", {"kind": "label_lower_request", "document_id": U, "to_level": "internal"})
    assert not valid("manage", {"kind": "label_lower_request", "document_id": U, "to_level": "internal", "reason": ""})
    assert not valid("manage", {"kind": "delete_label", "document_id": U})


# --- auth claims ---------------------------------------------------------

def test_valid_claims() -> None:
    assert valid("claims", claims())
    assert valid("claims", claims(actor_type="service", roles=["department-admin"]))
    assert valid("claims", claims(roles=["classification-approver"], max_assignable_level="restricted"))


@pytest.mark.parametrize("missing", ["tenant_id", "sub", "clearance_level", "department_ids", "exp", "revocation_epoch"])
def test_claims_require_core_fields(missing: str) -> None:
    bad = claims()
    del bad[missing]
    assert not valid("claims", bad)


def test_claims_reject_unknown_values_and_extras() -> None:
    assert not valid("claims", claims(clearance_level="secret"))
    assert not valid("claims", claims(actor_type="robot"))
    assert not valid("claims", claims(roles=["root"]))
    assert not valid("claims", claims(department_ids=[W, W]))
    assert not valid("claims", claims(is_admin=True))


@pytest.mark.parametrize("role", ["classification-approver", "break-glass-approver", "scan-exception-approver"])
def test_an_agent_can_never_hold_an_approver_role(role: str) -> None:
    assert not valid("claims", claims(actor_type="agent", roles=[role]))
    assert valid("claims", claims(actor_type="agent", roles=["department-admin"]))
    assert valid("claims", claims(actor_type="user", roles=[role]))


# --- AUTH-D98 amendment (plan AUTH-D98 rev 8, C7; IS-0 EG4 re-run) --------
# Written by the AUTH-D98 independent gate-test implementer (lean operating
# guide 2A.4), not by the builder.

def test_auth_d98_ingestion_token_shape_is_valid() -> None:
    issued = claims(aud="ingestion", jti="j-1", max_assignable_level="public", roles=["department-admin"], iat=1000, exp=1240)
    assert valid("claims", issued)
    assert valid("claims", {**issued, "aud": ["ingestion"]})
    assert valid("claims", claims(roles=["scan-exception-approver"]))


@pytest.mark.parametrize("aud", ["other", "Ingestion", "", ["other"], ["ingestion", "other"], [], ["ingestion", "ingestion"], 7, None])
def test_auth_d98_aud_other_than_ingestion_is_rejected(aud) -> None:
    assert not valid("claims", claims(aud=aud, jti="j-1"))


@pytest.mark.parametrize("jti", ["", 7, None, ["j-1"]])
def test_auth_d98_jti_must_be_a_non_empty_string(jti) -> None:
    assert not valid("claims", claims(aud="ingestion", jti=jti))


@pytest.mark.parametrize("roles", [["scan-exception-approver"], ["department-admin", "scan-exception-approver"]])
def test_auth_d98_scan_exception_approver_is_rejected_for_an_agent(roles) -> None:
    assert not valid("claims", claims(actor_type="agent", aud="ingestion", jti="j-1", roles=roles))
    assert valid("claims", claims(actor_type="user", aud="ingestion", jti="j-1", roles=roles))


def test_auth_d98_role_names_stay_closed() -> None:
    for role in ("superadmin", "tenant-admin", "Department-Admin", "scan_exception_approver"):
        assert not valid("claims", claims(roles=[role]))


def test_external_model_agent_is_capped_at_internal() -> None:
    assert valid("claims", claims(actor_type="agent", model_locality="external", clearance_level="internal"))
    assert valid("claims", claims(actor_type="agent", model_locality="external", clearance_level="public"))
    for level in ("confidential", "restricted", "executive_only"):
        assert not valid("claims", claims(actor_type="agent", model_locality="external", clearance_level=level))
    assert valid("claims", claims(actor_type="agent", model_locality="in_cluster", clearance_level="confidential"))


def test_model_locality_is_only_for_agents_and_known_values() -> None:
    assert not valid("claims", claims(actor_type="user", model_locality="in_cluster"))
    assert not valid("claims", claims(actor_type="service", model_locality="external", clearance_level="internal"))
    assert not valid("claims", claims(actor_type="agent", model_locality="cloud"))


def test_revocation_event() -> None:
    event = {"event_id": U, "tenant_id": V, "subject_id": W, "kind": "clearance_lowered", "effective_at": NOW, "revocation_epoch": 3}
    assert valid("revocation", event)
    assert not valid("revocation", {**event, "kind": "promoted"})
    assert not valid("revocation", {**event, "effective_at": "yesterday"})
    bad = copy.deepcopy(event)
    del bad["subject_id"]
    assert not valid("revocation", bad)


# --- v1 compatibility guard ----------------------------------------------
# A v1 contract may gain optional properties. It may not drop a property or
# require a new one. Make a breaking change in a new v2 directory instead.

V1_PROPERTIES = {
    "label": {"document_id", "tenant_id", "classification_level", "department_id", "owner_id", "eyes_only_ref", "review_date", "label_version"},
    "change": {"change_id", "document_id", "tenant_id", "change_type", "from_level", "to_level", "requested_by", "approved_by", "reason", "review_decision", "occurred_at", "label_version"},
    "event": {"classification_level", "department_id"},
    "claims": {"iss", "sub", "tenant_id", "actor_type", "clearance_level", "max_assignable_level", "department_ids", "roles", "iat", "exp", "revocation_epoch"},
    "revocation": {"event_id", "tenant_id", "subject_id", "kind", "effective_at", "revocation_epoch"},
}
V1_REQUIRED = {
    "label": {"document_id", "tenant_id", "classification_level", "department_id", "owner_id", "label_version"},
    "change": {"change_id", "document_id", "tenant_id", "change_type", "requested_by", "occurred_at", "label_version"},
    "event": {"classification_level", "department_id"},
    "claims": {"iss", "sub", "tenant_id", "actor_type", "clearance_level", "department_ids", "iat", "exp", "revocation_epoch"},
    "revocation": {"event_id", "tenant_id", "subject_id", "kind", "effective_at", "revocation_epoch"},
}


@pytest.mark.parametrize("name", sorted(V1_PROPERTIES))
def test_v1_never_drops_a_property_or_requires_a_new_one(name: str) -> None:
    schema = LOADED[name]
    assert V1_PROPERTIES[name] <= set(schema["properties"]), "a v1 property was removed"
    assert set(schema["required"]) <= V1_REQUIRED[name], "a v1 schema gained a required field"


def test_v1_enums_only_grow() -> None:
    assert set(["assigned", "raised", "lowered", "owner_reassigned", "eyes_only_changed", "review_recorded"]) <= set(LOADED["change"]["properties"]["change_type"]["enum"])
    assert set(["clearance_lowered", "department_removed", "eyes_only_removed", "subject_disabled"]) <= set(LOADED["revocation"]["properties"]["kind"]["enum"])
    assert set(["user", "service", "agent"]) <= set(LOADED["claims"]["properties"]["actor_type"]["enum"])
