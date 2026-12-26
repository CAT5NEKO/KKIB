import { useState, type FormEvent } from "react";
import { Link } from "@tanstack/react-router";
import { signupStart, signupVerify } from "../../entities/session/api";
import type { ChallengeResponse } from "../../shared/api/types";
import { OtpResendButton } from "../../shared/ui/OtpResendButton";
import { MIN_PASSWORD_LENGTH } from "../../shared/config/limits";
import styles from "./Pages.module.css";

export function SignupPage() {
  const [step, setStep] = useState<"form" | "otp" | "codes">("form");
  const [inviteCode, setInviteCode] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [otp, setOtp] = useState("");
  const [challenge, setChallenge] = useState<ChallengeResponse | null>(null);
  const [recoveryCodes, setRecoveryCodes] = useState<string[]>([]);
  const [error, setError] = useState("");
  const [pending, setPending] = useState(false);

  async function handleForm(event: FormEvent) {
    event.preventDefault();
    setPending(true);
    setError("");
    try {
      const result = await signupStart(inviteCode, email, password);
      setChallenge(result);
      setStep("otp");
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : "登録に失敗しました");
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
      const result = await signupVerify(challenge.challenge_id, otp);
      setRecoveryCodes(result.recovery_codes);
      setStep("codes");
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : "認証に失敗しました");
    } finally {
      setPending(false);
    }
  }

  if (step === "codes") {
    return (
      <main className={styles.authPage}>
        <h1 className={styles.heading}>復旧コード</h1>
        <p className={styles.muted}>
          このコードは一度しか表示されません。安全な場所に保管してください。
        </p>
        <ul className={styles.list}>
          {recoveryCodes.map((code) => (
            <li key={code} className={styles.listRow}>
              <code>{code}</code>
            </li>
          ))}
        </ul>
        <Link to="/login">ログインへ</Link>
      </main>
    );
  }

  return (
    <main className={styles.authPage}>
      <h1 className={styles.heading}>アカウント作成</h1>
      {step === "form" ? (
        <form className={styles.form} onSubmit={handleForm}>
          <label className={styles.field}>
            <span>招待コード</span>
            <input
              value={inviteCode}
              onChange={(event) => setInviteCode(event.target.value)}
              required
            />
          </label>
          <label className={styles.field}>
            <span>メールアドレス</span>
            <input
              type="email"
              value={email}
              onChange={(event) => setEmail(event.target.value)}
              required
            />
          </label>
          <label className={styles.field}>
            <span>パスワード</span>
            <input
              type="password"
              value={password}
              onChange={(event) => setPassword(event.target.value)}
              minLength={MIN_PASSWORD_LENGTH}
              required
            />
          </label>
          {error ? <p className={styles.error}>{error}</p> : null}
          <button type="submit" className={styles.primaryButton} disabled={pending}>
            続ける
          </button>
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
          <button type="submit" className={styles.primaryButton} disabled={pending}>
            登録する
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
