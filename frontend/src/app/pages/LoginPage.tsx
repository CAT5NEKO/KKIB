import { useState, type FormEvent } from "react";
import { Link, useNavigate } from "@tanstack/react-router";
import { loginStart, loginVerify } from "../../entities/session/api";
import type { ChallengeResponse } from "../../shared/api/types";
import { OtpResendButton } from "../../shared/ui/OtpResendButton";
import styles from "./Pages.module.css";

export function LoginPage() {
  const navigate = useNavigate();
  const [step, setStep] = useState<"credentials" | "otp">("credentials");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [otp, setOtp] = useState("");
  const [challenge, setChallenge] = useState<ChallengeResponse | null>(null);
  const [error, setError] = useState("");
  const [pending, setPending] = useState(false);

  async function handleCredentials(event: FormEvent) {
    event.preventDefault();
    setPending(true);
    setError("");
    try {
      const result = await loginStart(email, password);
      setChallenge(result);
      setStep("otp");
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : "ログインに失敗しました");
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
      await loginVerify(challenge.challenge_id, otp);
      await navigate({ to: "/" });
    } catch (caught) {
      setError(caught instanceof Error ? caught.message : "認証に失敗しました");
    } finally {
      setPending(false);
    }
  }

  return (
    <main className={styles.authPage}>
      <h1 className={styles.heading}>家計簿</h1>
      {step === "credentials" ? (
        <form className={styles.form} onSubmit={handleCredentials}>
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
              required
            />
          </label>
          {error ? <p className={styles.error}>{error}</p> : null}
          <button type="submit" className={styles.primaryButton} disabled={pending}>
            続ける
          </button>
          <Link to="/signup">招待コードをお持ちの方はこちら</Link>
          <Link to="/recover">パスワードを忘れた方</Link>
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
            ログイン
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
    </main>
  );
}
