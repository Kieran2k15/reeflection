import type { ReactElement } from 'react'
import { Link } from 'react-router'
import { SUPPORT_EMAIL } from '../shared/support'
import { useScrollToTop } from '../shared/useScrollToTop'

// /terms: the terms of use. Public, like /about and /privacy. Written to protect REEFlection first; have a lawyer
// review it before ads, affiliate links or sharing go live. Update the date with every change
export default function TermsPage(): ReactElement {
  useScrollToTop()
  return (
    <article className="about">
      <div className="page-head">
        <h1>Terms of use</h1>
        <p className="muted">Last updated December 30, 2026</p>
      </div>

      <section className="panel">
        <p>
          These terms are an agreement between you and REEFlection ("we", "us"). By using REEFlection you agree to them
          and to the <Link to="/privacy">privacy policy</Link>. If you don't agree, don't use REEFlection. You must be 18
          or older.
        </p>
      </section>

      <section className="panel" aria-labelledby="terms-risk">
        <h2 id="terms-risk">Diving is dangerous</h2>
        <p>
          Scuba diving can cause serious injury or death. REEFlection is a log of dives already done. It isn't a dive
          computer, a dive plan, training or professional advice. Its stats, alerts and reflections can be wrong or
          missing, and reflections are written by AI. Never rely on REEFlection to plan or make a dive. You alone are
          responsible for your diving and its risks, and you release us from any claim arising from your diving.
        </p>
      </section>

      <section className="panel" aria-labelledby="terms-account">
        <h2 id="terms-account">Your account</h2>
        <p>
          You're responsible for everything done with your account. We may suspend or delete any account, or refuse
          service to anyone, at any time, for any reason or none, with or without notice.
        </p>
      </section>

      <section className="panel" aria-labelledby="terms-content">
        <h2 id="terms-content">Your content</h2>
        <p>
          You keep ownership of the dive files, photos, notes and other content you add. You give us a worldwide,
          non-exclusive, royalty-free licence, which we may pass to the services we use, to host, store, copy, process,
          adapt and display your content to run and improve REEFlection, and for the uses in the privacy policy. It
          lasts while your content is on REEFlection, and for as long as copies stay in backups after that. You promise
          you have the right to add your content, and that it doesn't break the law or anyone's rights.
        </p>
      </section>

      <section className="panel" aria-labelledby="terms-use">
        <h2 id="terms-use">What you can't do</h2>
        <p>
          Don't use REEFlection to break the law; upload content that's illegal, harmful or someone else's; scrape,
          copy or resell it; probe, attack or overload it; get around its limits or security; or reverse engineer it.
        </p>
      </section>

      <section className="panel" aria-labelledby="terms-beta">
        <h2 id="terms-beta">Changes and lost data</h2>
        <p>
          REEFlection is in beta. We may change, suspend or end any part of it, or all of it, at any time without
          notice. Your content can be lost. Keep your own copies of anything you upload. We aren't responsible for lost
          content.
        </p>
      </section>

      <section className="panel" aria-labelledby="terms-third">
        <h2 id="terms-third">Other sites, ads and links</h2>
        <p>
          REEFlection may show ads and links to other sites, some of which pay us a commission. We don't control those
          sites or what they sell, and aren't responsible for them. Anything you buy or book there is between you and
          them.
        </p>
      </section>

      <section className="panel" aria-labelledby="terms-maps">
        <h2 id="terms-maps">Google Maps</h2>
        <p>
          REEFlection includes Google Maps features and content. Your use of them is subject to the current{' '}
          <a href="https://maps.google.com/help/terms_maps/" target="_blank" rel="noreferrer">Google Maps/Google Earth Additional Terms of Service</a>{' '}
          and <a href="https://policies.google.com/privacy" target="_blank" rel="noreferrer">Google Privacy Policy</a>.
        </p>
      </section>

      <section className="panel" aria-labelledby="terms-warranty">
        <h2 id="terms-warranty">No warranties</h2>
        <p>
          REEFLECTION IS PROVIDED "AS IS" AND "AS AVAILABLE", WITHOUT WARRANTIES OF ANY KIND, EXPRESS OR IMPLIED,
          INCLUDING MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE, ACCURACY AND NON-INFRINGEMENT. WE DON'T PROMISE
          THAT IT WILL WORK, BE AVAILABLE, BE SECURE, OR KEEP YOUR CONTENT.
        </p>
      </section>

      <section className="panel" aria-labelledby="terms-liability">
        <h2 id="terms-liability">Limits on our liability</h2>
        <p>
          TO THE FULLEST EXTENT THE LAW ALLOWS, WE AREN'T LIABLE FOR ANY INDIRECT, INCIDENTAL, SPECIAL, CONSEQUENTIAL OR
          PUNITIVE DAMAGES, LOST DATA OR PROFITS, OR PERSONAL INJURY OR DEATH ARISING FROM YOUR DIVING, EVEN IF WE WERE
          TOLD THEY WERE POSSIBLE. OUR TOTAL LIABILITY FOR ANY CLAIM IS LIMITED TO THE GREATER OF WHAT YOU PAID US IN THE
          12 MONTHS BEFORE THE CLAIM AND US$50.
        </p>
      </section>

      <section className="panel" aria-labelledby="terms-indemnity">
        <h2 id="terms-indemnity">Indemnity</h2>
        <p>
          You'll defend and pay for any claim, loss or cost, including lawyers' fees, that we face because of your
          content, your use of REEFlection, your diving, or your breaking these terms.
        </p>
      </section>

      <section className="panel" aria-labelledby="terms-disputes">
        <h2 id="terms-disputes">Disputes</h2>
        <p>
          These terms are governed by the laws of Nevada, USA. Any dispute will be settled by binding arbitration, on
          an individual basis, under the American Arbitration Association's consumer rules, except that either side may
          bring an individual claim in small claims court. YOU AND WE GIVE UP THE RIGHT TO A JURY TRIAL AND TO TAKE PART
          IN A CLASS ACTION. You can opt out of arbitration by emailing us within 30 days of first agreeing to these
          terms. Any claim must be brought within one year of when it arose.
        </p>
      </section>

      <section className="panel" aria-labelledby="terms-changes">
        <h2 id="terms-changes">Changes to these terms</h2>
        <p>
          We may change these terms at any time by posting the new version here with a new date. Using REEFlection after
          that means you accept them. If a part of these terms can't be enforced, the rest still applies. These terms and
          the privacy policy are the whole agreement between you and us.
        </p>
      </section>

      <section className="panel" aria-labelledby="terms-contact">
        <h2 id="terms-contact">Contact</h2>
        <p>Email <a href={`mailto:${SUPPORT_EMAIL}`}>{SUPPORT_EMAIL}</a>.</p>
      </section>
    </article>
  )
}
