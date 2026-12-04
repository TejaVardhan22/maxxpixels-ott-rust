import { useState } from "react";
import { Button, Input, QRCode, Typography } from "antd";

interface AuthenticatorStep {
  mfaStage: "contact" | "enroll" | "authenticator";
  mfaChallenge?: string;
  enrollmentToken?: string;
  authenticatorUri?: string;
  manualKey?: string;
}

export function usePortalAuthenticator() {
  const [step, setStep] = useState<AuthenticatorStep>();
  const [code, setCode] = useState("");
  const challenge = step?.mfaStage === "contact"
    ? { mfaChallenge: step.mfaChallenge, mfaCode: code }
    : { authenticatorCode: code, enrollmentToken: step?.enrollmentToken };

  return {
    challenge,
    active: Boolean(step),
    ready: !step || code.length === 6,
    advance(data: AuthenticatorStep & { mfaRequired?: boolean }) {
      if (!data?.mfaRequired) return false;
      setStep(data);
      setCode("");
      return true;
    },
    field: step && (
      <div style={{ marginBottom: 16 }}>
        {step.mfaStage === "enroll" && step.authenticatorUri && (
          <div style={{ marginBottom: 12 }}>
            <Typography.Title level={5}>Set up Google Authenticator</Typography.Title>
            <Typography.Paragraph>In Google Authenticator, tap + and choose Scan a QR code. Scan this code, then enter the six-digit code below.</Typography.Paragraph>
            <QRCode
              value={step.authenticatorUri}
              type="svg"
              color="#000"
              bgColor="#fff"
              marginSize={4}
              role="img"
              aria-label="Google Authenticator setup QR code"
            />
            {step.manualKey && (
              <Typography.Text code style={{ display: "block", marginTop: 8 }}>Manual setup key {step.manualKey}</Typography.Text>
            )}
          </div>
        )}
        {step.mfaStage === "contact" && <Typography.Paragraph>Enter the verification code sent to your account contact to see your Google Authenticator setup QR code.</Typography.Paragraph>}
        {step.mfaStage === "authenticator" && <Typography.Paragraph>Enter the current code from Google Authenticator.</Typography.Paragraph>}
        <Input aria-label="Sign-in code" placeholder="Six-digit sign-in code" value={code}
          onChange={(e) => setCode(e.target.value.replace(/\D/g, ""))} maxLength={6} inputMode="numeric" autoComplete="one-time-code" />
        <Button type="link" htmlType="button" onClick={() => { setStep(undefined); setCode(""); }}>
          Start sign-in again
        </Button>
      </div>
    ),
  };
}
