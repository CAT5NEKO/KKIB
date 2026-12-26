import { useState, type FormEvent } from "react";
import { Link } from "@tanstack/react-router";
import { passwordResetComplete, passwordResetStart } from "../../entities/session/api";
import type { ChallengeResponse } from "../../shared/api/types";
import { OtpResendButton } from "../../shared/ui/OtpResendButton";
import { MIN_PASSWORD_LENGTH } from "../../shared/config/limits";
import styles from "./Pages.module.css";

export function RecoverPage() {
  const [step, setStep] = useState<"email" | "complete" | "done">("email");
  const [email, setEmail] = useState("");
  const [challenge, setChallenge] = useState<ChallengeResponse | null>(null);
  const [otp, setOtp] = useState("");
  const [recoveryCode, setRecoveryCode] = useState("");
  const [newPassword, setNewPassword] = useState("");
  const [error, setError] = useState("");
  const [pending, setPending] = useState(false);

  async function handleEmail(event: FormEvent) {
    event.preventDefault();
    setPending(true);
    setError("");
    try {
      const result = await passwordResetStart(email);
      setChallenge(result);
      setStep("complete");
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : "再設定に失敗しました");
    } finally {
      setPending(false);
    }
  }

  async function handleComplete(event: FormEvent) {
    event.preventDefault();
    if (!challenge) {
      return;
    }
    setPending(true);
    setError("");
    try {
      await passwordResetComplete(challenge.challenge_id, otp, recoveryCode, newPassword);
      setStep("done");
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : "再設定に失敗しました");
    } finally {
      setPending(false);
    }
  }

  if (step === "done") {
    return (
      <main className={styles.authPage}>
        <h1 className={styles.heading}>パスワード再設定完了</h1>
        <p className={styles.muted}>新しいパスワードでログインしてください。</p>
        <Link to="/login">ログインへ</Link>
      </main>
    );
  }

  return (
    <main className={styles.authPage}>
      <h1 className={styles.heading}>パスワード再設定</h1>
      {step === "email" ? (
        <form className={styles.form} onSubmit={handleEmail}>
          <label className={styles.field}>
            <span>メールアドレス</span>
            <input
              type="email"
              value={email}
              onChange={(event) => setEmail(event.target.value)}
              required
            />
          </label>
          {error ? <p className={styles.error}>{error}</p> : null}
          <button type="submit" className={styles.primaryButton} disabled={pending}>
            認証コードを送る
          </button>
        </form>
      ) : (
        <form className={styles.form} onSubmit={handleComplete}>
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
          <label className={styles.field}>
            <span>復旧コード</span>
            <input
              value={recoveryCode}
              onChange={(event) => setRecoveryCode(event.target.value)}
              required
            />
          </label>
          <label className={styles.field}>
            <span>新しいパスワード</span>
            <input
              type="password"
              value={newPassword}
              onChange={(event) => setNewPassword(event.target.value)}
              minLength={MIN_PASSWORD_LENGTH}
              required
            />
          </label>
          {error ? <p className={styles.error}>{error}</p> : null}
          <button type="submit" className={styles.primaryButton} disabled={pending}>
            再設定する
          </button>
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
        </form>
      )}
      <Link to="/login">ログインへ戻る</Link>
    </main>
  );
}
