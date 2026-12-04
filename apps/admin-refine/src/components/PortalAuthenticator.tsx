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
  const [contactCode, setContactCode] = useState("");
  const [authenticatorCode, setAuthenticatorCode] = useState("");
  const needsContact = step?.mfaStage === "contact";
  const needsAuthenticator = Boolean(step && (!needsContact || step.authenticatorUri));
  const challenge = {
    mfaChallenge: needsContact ? step.mfaChallenge : undefined,
    mfaCode: needsContact ? contactCode : undefined,
    authenticatorCode: needsAuthenticator ? authenticatorCode : undefined,
    enrollmentToken: step?.enrollmentToken,
  };

  return {
    challenge,
    active: Boolean(step),
    ready: (!needsContact || contactCode.length === 6) && (!needsAuthenticator || authenticatorCode.length === 6),
    advance(data: AuthenticatorStep & { mfaRequired?: boolean }) {
      if (!data?.mfaRequired) return false;
      setStep(data);
      setContactCode("");
      setAuthenticatorCode("");
      return true;
    },
    field: step && (
      <div style={{ marginBottom: 16 }}>
        {step.authenticatorUri && (
          <div style={{ marginBottom: 12 }}>
            <Typography.Title level={5}>Set up Google Authenticator</Typography.Title>
            <Typography.Paragraph>In Google Authenticator, tap +, choose Scan a QR code, and scan the code below.</Typography.Paragraph>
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
        {needsContact && (
          <div style={{ marginBottom: 12 }}>
            <label htmlFor="portal-contact-code">Code sent to your email or phone</label>
            <Input id="portal-contact-code" placeholder="Six-digit verification code" value={contactCode}
              onChange={(e) => setContactCode(e.target.value.replace(/\D/g, ""))} maxLength={6} inputMode="numeric" autoComplete="one-time-code" />
          </div>
        )}
        {needsAuthenticator && (
          <div>
            <label htmlFor="portal-authenticator-code">Code from Google Authenticator</label>
            <Input id="portal-authenticator-code" placeholder="Six-digit authenticator code" value={authenticatorCode}
              onChange={(e) => setAuthenticatorCode(e.target.value.replace(/\D/g, ""))} maxLength={6} inputMode="numeric"
              autoComplete={needsContact ? "off" : "one-time-code"} />
          </div>
        )}
        <Button type="link" htmlType="button" onClick={() => { setStep(undefined); setContactCode(""); setAuthenticatorCode(""); }}>
          Start sign-in again
        </Button>
      </div>
    ),
  };
}
