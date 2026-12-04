import { useEffect, useState } from "react";
import { Select, Space, Typography, message } from "antd";
import { apiGet, apiPut } from "../providers/api";

type Mode = "inherit" | "required" | "disabled";

interface ProducerMFAPolicy {
  mode: Mode;
  required: boolean;
  editable: boolean;
}

const modes = [
  { value: "inherit", label: "Use default" },
  { value: "required", label: "Require MFA" },
  { value: "disabled", label: "Disable MFA" },
];

export function ProducerMFASetting({ userId }: { userId: number | string }) {
  const path = `/admin/producers/accounts/${encodeURIComponent(userId)}/mfa-policy`;
  const [policy, setPolicy] = useState<ProducerMFAPolicy>();
  const [saving, setSaving] = useState(false);
  const [loadError, setLoadError] = useState(false);

  useEffect(() => {
    let active = true;
    void apiGet<ProducerMFAPolicy>(path)
      .then(value => { if (active) setPolicy(value); })
      .catch(() => { if (active) setLoadError(true); });
    return () => { active = false; };
  }, [path]);

  const save = async (mode: Mode) => {
    setSaving(true);
    try {
      setPolicy(await apiPut<ProducerMFAPolicy>(path, { mode }));
      message.success("Producer MFA setting saved");
    } catch (error) {
      message.error(error instanceof Error ? error.message : "Could not save Producer MFA setting");
    } finally {
      setSaving(false);
    }
  };

  return (
    <Space direction="vertical">
      <Select<Mode>
        aria-label="Producer MFA setting"
        value={policy?.mode}
        placeholder={loadError ? "Setting unavailable" : "Loading setting"}
        options={modes}
        loading={saving || (!policy && !loadError)}
        disabled={!policy?.editable || saving}
        onChange={save}
        style={{ minWidth: 180 }}
      />
      {policy && (
        <Typography.Text type="secondary">
          {policy.editable
            ? (policy.required ? "Google Authenticator required" : "Password-only sign-in allowed")
            : "Google Authenticator is required for this account."}
        </Typography.Text>
      )}
    </Space>
  );
}
