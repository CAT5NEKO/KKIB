import { useState, type FormEvent } from "react";
import { ApiError } from "../../shared/api/client";
import type { ChallengeResponse } from "../../shared/api/types";
import { stepUpStart, stepUpVerify } from "../../entities/session/api";
import { OtpResendButton } from "../../shared/ui/OtpResendButton";
import styles from "./StepUpDialog.module.css";

type Props = {
  onCancel: () => void;
  onSuccess: () => void;
};

export function StepUpDialog({ onCancel, onSuccess }: Props) {
  const [step, setStep] = useState<"password" | "otp">("password");
  const [password, setPassword] = useState("");
  const [otp, setOtp] = useState("");
  const [challenge, setChallenge] = useState<ChallengeResponse | null>(null);
  const [error, setError] = useState("");
  const [pending, setPending] = useState(false);

  async function handlePassword(event: FormEvent) {
    event.preventDefault();
    setPending(true);
    setError("");
    try {
      const result = await stepUpStart(password);
      setChallenge(result);
      setStep("otp");
    } catch (caught) {
      setError(caught instanceof ApiError ? caught.message : "再認証に失敗しました");
    } finally {
      setPending(false);
    }
  }

  async function handleOtp(event: FormEvent) {
    event.preventDefault();
    if (!challenge) {
      return;
    }
    setPending(true);
    setError("");
    try {
      await stepUpVerify(challenge.challenge_id, otp);
      onSuccess();
    } catch (caught) {
      setError(caught instanceof ApiError ? caught.message : "再認証に失敗しました");
    } finally {
      setPending(false);
    }
  }

  return (
    <div className={styles.overlay} role="presentation">
      <div className={styles.dialog} role="dialog" aria-modal="true" aria-label="再認証">
        <h2 className={styles.title}>再認証</h2>
        {step === "password" ? (
          <form className={styles.form} onSubmit={handlePassword}>
            <label className={styles.field}>
              <span>パスワード</span>
              <input
                type="password"
                value={password}
                onChange={(event) => setPassword(event.target.value)}
                required
              />
            </label>
            {error ? <p className={styles.error}>{error}</p> : null}
            <div className={styles.actions}>
              <button type="button" className={styles.secondaryButton} onClick={onCancel}>
                キャンセル
              </button>
              <button type="submit" className={styles.primaryButton} disabled={pending}>
                続ける
              </button>
            </div>
          </form>
        ) : (
          <form className={styles.form} onSubmit={handleOtp}>
            <label className={styles.field}>
              <span>認証コード</span>
              <input
                inputMode="numeric"
                pattern="[0-9]{6}"
                maxLength={6}
                value={otp}
                onChange={(event) => setOtp(event.target.value)}
                required
              />
            </label>
            {error ? <p className={styles.error}>{error}</p> : null}
            {challenge ? (
              <OtpResendButton
                challengeId={challenge.challenge_id}
                resendAfter={challenge.resend_after}
                onResent={(next) => {
                  setChallenge(next);
                  setOtp("");
                  setError("");
                }}
                onError={setError}
              />
            ) : null}
            <div className={styles.actions}>
              <button type="button" className={styles.secondaryButton} onClick={onCancel}>
                キャンセル
              </button>
              <button type="submit" className={styles.primaryButton} disabled={pending}>
                確認
              </button>
            </div>
          </form>
        )}
      </div>
    </div>
  );
}
