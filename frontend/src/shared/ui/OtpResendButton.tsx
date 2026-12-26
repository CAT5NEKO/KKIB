import { useEffect, useState } from "react";
import { resendOTP } from "../../entities/session/api";
import type { ChallengeResponse } from "../api/types";
import styles from "./OtpResendButton.module.css";

const countdownTickMs = 1000;

type Props = {
  challengeId: string;
  resendAfter: number;
  onResent: (challenge: ChallengeResponse) => void;
  onError: (message: string) => void;
};

export function OtpResendButton({ challengeId, resendAfter, onResent, onError }: Props) {
  const [remaining, setRemaining] = useState(Math.max(0, resendAfter));
  const [pending, setPending] = useState(false);
  const [notice, setNotice] = useState("");

  useEffect(() => {
    if (remaining <= 0) {
      return;
    }
    const timer = window.setTimeout(() => {
      setRemaining((value) => Math.max(0, value - 1));
    }, countdownTickMs);
    return () => window.clearTimeout(timer);
  }, [remaining]);

  async function handleResend() {
    setPending(true);
    setNotice("");
    try {
      const next = await resendOTP(challengeId);
      setRemaining(Math.max(0, next.resend_after));
      setNotice("認証コードを再送信しました");
      onResent(next);
    } catch (caught) {
      onError(caught instanceof Error ? caught.message : "再送信に失敗しました");
    } finally {
      setPending(false);
    }
  }

  return (
    <div className={styles.wrapper}>
      <button
        type="button"
        className={styles.button}
        disabled={pending || remaining > 0}
        onClick={handleResend}
      >
        {pending ? "送信中" : remaining > 0 ? `再送信まであと${remaining}秒` : "認証コードを再送信"}
      </button>
      {notice ? (
        <p className={styles.notice} role="status">
          {notice}
        </p>
      ) : null}
    </div>
  );
}
