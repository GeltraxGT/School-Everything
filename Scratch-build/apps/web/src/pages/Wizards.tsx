// Multi-step create wizards (CHANGES.md §4.2, ref 2): Admit
// student and Create fee plan. Each is a centred WizardSheet with
// a VerticalStepper on the left and the step form on the right;
// Continue is pinned at the bottom and stays disabled until the
// active step is valid. Every create is a real POST with an
// idempotency key; a failure stays on the review step with the
// server message and its correlation id. Option lists come from
// the real list endpoints; a list that 403s renders the shared
// ErrorState, never an empty picker and never a fabricated id.
import { useState, type CSSProperties } from 'react';
import { useNavigate } from 'react-router-dom';
import { useQueryClient } from '@tanstack/react-query';
import { WizardSheet } from '../components/ui-lavender/WizardSheet';
import { illustrationSrc, illustrations } from '../components/ui-lavender';
import { EmptyState, ErrorState, Skeleton, useApiQuery } from '../components/ui';
import type { StepperStep } from '../components/ui-lavender/types';
import { api, ApiError } from '../lib/api';
import type { AcademicStructure, AcademicYear, FeeHead, ListResponse } from '../lib/types';

const inputStyle: CSSProperties = {
  width: '100%',
  boxSizing: 'border-box',
  padding: 'var(--spacing-sm)',
  borderRadius: 'var(--radius-control)',
  border: '1px solid var(--color-surfaceBorder)',
  background: 'var(--color-surfaceSurface)',
  color: 'var(--color-textTextPrimary)',
  fontSize: 'var(--text-body-size)',
  fontFamily: 'inherit',
};

const labelStyle: CSSProperties = {
  display: 'block',
  fontSize: 'var(--text-label-size)',
  color: 'var(--color-textTextSecondary)',
  marginBottom: 'var(--spacing-xs)',
};

const fieldWrap: CSSProperties = { marginBottom: 'var(--spacing-md)' };

function stepsFor(labels: string[], current: number, done: boolean[]): StepperStep[] {
  return labels.map((label, i) => ({
    id: `step-${i}`,
    label,
    status: done[i] ? 'done' : i === current ? 'active' : 'todo',
  }));
}

function ReviewRow({ label, value }: { label: string; value: string }) {
  return (
    <div
      style={{
        display: 'flex',
        justifyContent: 'space-between',
        gap: 'var(--spacing-md)',
        padding: 'var(--spacing-sm) 0',
        borderBottom: '1px solid var(--color-surfaceDivider)',
      }}
    >
      <span style={{ color: 'var(--color-textTextSecondary)' }}>{label}</span>
      <span style={{ fontWeight: 600, textAlign: 'right' }}>{value}</span>
    </div>
  );
}

function SubmitError({ error }: { error: ApiError }) {
  return (
    <div role="alert" style={{ marginTop: 'var(--spacing-md)' }}>
      <p style={{ margin: 0, color: 'var(--color-statusDanger)', fontWeight: 600 }}>{error.message}</p>
      {error.correlationId ? (
        <p style={{ margin: 'var(--spacing-xs) 0 0', color: 'var(--color-textTextMuted)', fontSize: 'var(--text-caption-size)' }}>
          Reference: <span className="tnum">{error.correlationId}</span>
        </p>
      ) : null}
    </div>
  );
}

function WizardSuccess({ title, body, doneLabel, onDone }: { title: string; body: string; doneLabel: string; onDone: () => void }) {
  return (
    <div data-testid="wizard-success" style={{ textAlign: 'center', padding: 'var(--spacing-xl) 0' }}>
      <p style={{ fontSize: 'var(--text-title-size)', fontWeight: 600, margin: 0 }}>{title}</p>
      <p style={{ color: 'var(--color-textTextSecondary)' }}>{body}</p>
      <button type="button" data-testid="wizard-done" onClick={onDone} className="lv-interactive" style={{ border: 'none', background: 'var(--color-brandPrimary)', color: 'var(--color-brandOnPrimary)', borderRadius: 'var(--radius-button)', padding: 'var(--spacing-sm) var(--spacing-lg)', minHeight: 'var(--touch-min-target)', fontWeight: 600, cursor: 'pointer' }}>
        {doneLabel}
      </button>
    </div>
  );
}

function OptionList<T extends { id: string }>({
  title,
  options,
  render,
  selectedId,
  onSelect,
  testId,
}: {
  title: string;
  options: T[];
  render: (option: T) => string;
  selectedId: string | null;
  onSelect: (option: T) => void;
  testId: string;
}) {
  return (
    <fieldset style={{ border: 'none', margin: 0, padding: 0, marginBottom: 'var(--spacing-lg)' }}>
      <legend style={{ fontWeight: 600, marginBottom: 'var(--spacing-sm)', padding: 0 }}>{title}</legend>
      {options.map((option) => (
        <label key={option.id} data-testid={`${testId}-${option.id}`} style={{ display: 'flex', gap: 'var(--spacing-sm)', alignItems: 'center', padding: 'var(--spacing-sm) 0', cursor: 'pointer' }}>
          <input type="radio" name={testId} checked={selectedId === option.id} onChange={() => onSelect(option)} />
          <span>{render(option)}</span>
        </label>
      ))}
    </fieldset>
  );
}

export function AdmitStudentWizard() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [step, setStep] = useState(0);
  const [firstName, setFirstName] = useState('');
  const [lastName, setLastName] = useState('');
  const [dob, setDob] = useState('');
  const [structure, setStructure] = useState<AcademicStructure | null>(null);
  const [year, setYear] = useState<AcademicYear | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [submitError, setSubmitError] = useState<ApiError | null>(null);
  const [submittedName, setSubmittedName] = useState<string | null>(null);

  const structuresQuery = useApiQuery<ListResponse<AcademicStructure>>(['structures'], '/api/v1/academics/structures', { page: '1', page_size: '50' });
  const yearsQuery = useApiQuery<ListResponse<AcademicYear>>(['academic-years'], '/api/v1/institution/academic-years', { page: '1', page_size: '50' });

  const applicantValid = firstName.trim() !== '' && lastName.trim() !== '' && dob !== '';
  const applyingForValid = structure !== null && year !== null;
  const canContinue = step === 0 ? applicantValid : step === 1 ? applyingForValid : true;

  const close = () => navigate('/people/admissions');

  async function submit() {
    if (!structure || !year) return;
    setSubmitting(true);
    setSubmitError(null);
    try {
      await api.post('/api/v1/admissions/applications', {
        applicant_first_name: firstName.trim(),
        applicant_last_name: lastName.trim(),
        date_of_birth: dob,
        applying_for_structure_id: structure.id,
        academic_year_id: year.id,
      }, crypto.randomUUID());
      await queryClient.invalidateQueries({ queryKey: ['applications'] });
      setSubmittedName(`${firstName.trim()} ${lastName.trim()}`);
    } catch (e) {
      setSubmitError(e instanceof ApiError ? e : new ApiError('platform.unknown', 'Could not submit the application.', 0, ''));
    } finally {
      setSubmitting(false);
    }
  }

  function next() {
    if (step < 2) setStep(step + 1);
    else if (submittedName === null) void submit();
  }

  function back() {
    if (step > 0) setStep(step - 1);
    else close();
  }

  const steps = stepsFor(['Applicant', 'Applying for', 'Review'], step, [step > 0, step > 1, submittedName !== null]);

  return (
    <WizardSheet
      title="Admit student"
      subtitle="A new admission application for your school"
      steps={steps}
      currentStep={step}
      canContinue={canContinue && submittedName === null}
      continueLabel={step === 2 ? 'Submit application' : 'Continue'}
      submitting={submitting}
      illustrationSrc={illustrationSrc(illustrations.onboarding)}
      onBack={back}
      onContinue={next}
      onClose={close}
      testId="admit-student-wizard"
    >
      {submittedName !== null ? (
        <WizardSuccess title={`Application submitted for ${submittedName}.`} body="The school reviews applications in the admissions queue." doneLabel="Back to admissions" onDone={close} />
      ) : step === 0 ? (
        <div>
          <div style={fieldWrap}>
            <label htmlFor="wizard-first-name" style={labelStyle}>Applicant first name</label>
            <input id="wizard-first-name" data-testid="wizard-first-name" style={inputStyle} value={firstName} onChange={(e) => setFirstName(e.target.value)} autoComplete="given-name" />
          </div>
          <div style={fieldWrap}>
            <label htmlFor="wizard-last-name" style={labelStyle}>Applicant last name</label>
            <input id="wizard-last-name" data-testid="wizard-last-name" style={inputStyle} value={lastName} onChange={(e) => setLastName(e.target.value)} autoComplete="family-name" />
          </div>
          <div style={fieldWrap}>
            <label htmlFor="wizard-dob" style={labelStyle}>Date of birth</label>
            <input id="wizard-dob" data-testid="wizard-dob" type="date" style={inputStyle} value={dob} onChange={(e) => setDob(e.target.value)} />
          </div>
        </div>
      ) : step === 1 ? (
        <div>
          {structuresQuery.isPending || yearsQuery.isPending ? (
            <Skeleton testId="wizard-loading" lines={4} />
          ) : structuresQuery.isError ? (
            <ErrorState error={structuresQuery.error} onRetry={() => void structuresQuery.refetch()} />
          ) : yearsQuery.isError ? (
            <ErrorState error={yearsQuery.error} onRetry={() => void yearsQuery.refetch()} />
          ) : (structuresQuery.data?.data ?? []).length === 0 && (yearsQuery.data?.data ?? []).length === 0 ? (
            <EmptyState title="Nothing to apply for" body="No grades or academic years are listed for this school yet. Ask an administrator to set them up." />
          ) : (
            <>
              <OptionList
                title="Grade"
                testId="wizard-structure"
                options={structuresQuery.data?.data ?? []}
                render={(s) => (s.code ? `${s.name} · ${s.code}` : s.name)}
                selectedId={structure?.id ?? null}
                onSelect={(s) => {
                  setStructure(s);
                  const match = (yearsQuery.data?.data ?? []).find((y) => y.id === s.academic_year_id);
                  if (match) setYear(match);
                }}
              />
              <OptionList
                title="Academic year"
                testId="wizard-year"
                options={yearsQuery.data?.data ?? []}
                render={(y) => y.name}
                selectedId={year?.id ?? null}
                onSelect={setYear}
              />
            </>
          )}
        </div>
      ) : (
        <div>
          <ReviewRow label="Name" value={`${firstName.trim()} ${lastName.trim()}`} />
          <ReviewRow label="Date of birth" value={dob} />
          <ReviewRow label="Grade" value={structure?.name ?? ''} />
          <ReviewRow label="Academic year" value={year?.name ?? ''} />
          {submitError ? <SubmitError error={submitError} /> : null}
        </div>
      )}
    </WizardSheet>
  );
}

export function CreateFeePlanWizard() {
  const navigate = useNavigate();
  const queryClient = useQueryClient();
  const [step, setStep] = useState(0);
  const [name, setName] = useState('');
  const [amount, setAmount] = useState('');
  const [currency, setCurrency] = useState('INR');
  const [instalments, setInstalments] = useState('1');
  const [feeHead, setFeeHead] = useState<FeeHead | null>(null);
  const [year, setYear] = useState<AcademicYear | null>(null);
  const [submitting, setSubmitting] = useState(false);
  const [submitError, setSubmitError] = useState<ApiError | null>(null);
  const [submittedName, setSubmittedName] = useState<string | null>(null);

  const feeHeadsQuery = useApiQuery<ListResponse<FeeHead>>(['fee-heads'], '/api/v1/finance/fee-heads', { page: '1', page_size: '50' });
  const yearsQuery = useApiQuery<ListResponse<AcademicYear>>(['academic-years'], '/api/v1/institution/academic-years', { page: '1', page_size: '50' });

  const amountValue = Number(amount);
  const planValid =
    name.trim() !== '' && amount.trim() !== '' && Number.isFinite(amountValue) && amountValue > 0 && /^[A-Za-z]{3}$/.test(currency.trim()) && Number(instalments) >= 1;
  const headYearValid = feeHead !== null && year !== null;
  const canContinue = step === 0 ? planValid : step === 1 ? headYearValid : true;

  const close = () => navigate('/finance/fee-plans');

  async function submit() {
    if (!feeHead || !year) return;
    setSubmitting(true);
    setSubmitError(null);
    try {
      await api.post('/api/v1/finance/fee-plans', {
        name: name.trim(),
        amount: amountValue,
        currency: currency.trim().toUpperCase(),
        fee_head_id: feeHead.id,
        academic_year_id: year.id,
        instalment_count: Number(instalments),
        is_active: true,
      }, crypto.randomUUID());
      await queryClient.invalidateQueries({ queryKey: ['fee-plans'] });
      setSubmittedName(name.trim());
    } catch (e) {
      setSubmitError(e instanceof ApiError ? e : new ApiError('platform.unknown', 'Could not create the fee plan.', 0, ''));
    } finally {
      setSubmitting(false);
    }
  }

  function next() {
    if (step < 2) setStep(step + 1);
    else if (submittedName === null) void submit();
  }

  function back() {
    if (step > 0) setStep(step - 1);
    else close();
  }

  const steps = stepsFor(['Plan', 'Fee head & year', 'Review'], step, [step > 0, step > 1, submittedName !== null]);

  return (
    <WizardSheet
      title="Create fee plan"
      subtitle="A plan an invoice can charge against"
      steps={steps}
      currentStep={step}
      canContinue={canContinue && submittedName === null}
      continueLabel={step === 2 ? 'Create fee plan' : 'Continue'}
      submitting={submitting}
      onBack={back}
      onContinue={next}
      onClose={close}
      testId="create-fee-plan-wizard"
    >
      {submittedName !== null ? (
        <WizardSuccess title={`Fee plan “${submittedName}” created.`} body="New invoices can now use this plan." doneLabel="Back to fee plans" onDone={close} />
      ) : step === 0 ? (
        <div>
          <div style={fieldWrap}>
            <label htmlFor="wizard-plan-name" style={labelStyle}>Plan name</label>
            <input id="wizard-plan-name" data-testid="wizard-plan-name" style={inputStyle} value={name} onChange={(e) => setName(e.target.value)} />
          </div>
          <div style={fieldWrap}>
            <label htmlFor="wizard-plan-amount" style={labelStyle}>Amount (in the tenant currency)</label>
            <input id="wizard-plan-amount" data-testid="wizard-plan-amount" type="number" min="0" step="0.01" style={inputStyle} value={amount} onChange={(e) => setAmount(e.target.value)} />
          </div>
          <div style={{ display: 'flex', gap: 'var(--spacing-md)' }}>
            <div style={{ ...fieldWrap, flex: 1 }}>
              <label htmlFor="wizard-plan-currency" style={labelStyle}>Currency</label>
              <input id="wizard-plan-currency" data-testid="wizard-plan-currency" style={inputStyle} value={currency} maxLength={3} onChange={(e) => setCurrency(e.target.value.toUpperCase())} />
            </div>
            <div style={{ ...fieldWrap, flex: 1 }}>
              <label htmlFor="wizard-plan-instalments" style={labelStyle}>Instalments</label>
              <input id="wizard-plan-instalments" data-testid="wizard-plan-instalments" type="number" min="1" step="1" style={inputStyle} value={instalments} onChange={(e) => setInstalments(e.target.value)} />
            </div>
          </div>
        </div>
      ) : step === 1 ? (
        <div>
          {feeHeadsQuery.isPending || yearsQuery.isPending ? (
            <Skeleton testId="wizard-loading" lines={4} />
          ) : feeHeadsQuery.isError ? (
            <ErrorState error={feeHeadsQuery.error} onRetry={() => void feeHeadsQuery.refetch()} />
          ) : yearsQuery.isError ? (
            <ErrorState error={yearsQuery.error} onRetry={() => void yearsQuery.refetch()} />
          ) : (feeHeadsQuery.data?.data ?? []).length === 0 && (yearsQuery.data?.data ?? []).length === 0 ? (
            <EmptyState title="Nothing to build a plan from" body="No fee heads or academic years are listed yet. Ask an administrator to set them up." />
          ) : (
            <>
              <OptionList
                title="Fee head"
                testId="wizard-fee-head"
                options={feeHeadsQuery.data?.data ?? []}
                render={(h) => `${h.name} · ${h.category}`}
                selectedId={feeHead?.id ?? null}
                onSelect={setFeeHead}
              />
              <OptionList
                title="Academic year"
                testId="wizard-year"
                options={yearsQuery.data?.data ?? []}
                render={(y) => y.name}
                selectedId={year?.id ?? null}
                onSelect={setYear}
              />
            </>
          )}
        </div>
      ) : (
        <div>
          <ReviewRow label="Plan" value={name.trim()} />
          <ReviewRow label="Amount" value={`${amountValue} ${currency.trim().toUpperCase()}`} />
          <ReviewRow label="Instalments" value={String(Number(instalments))} />
          <ReviewRow label="Fee head" value={feeHead?.name ?? ''} />
          <ReviewRow label="Academic year" value={year?.name ?? ''} />
          {submitError ? <SubmitError error={submitError} /> : null}
        </div>
      )}
    </WizardSheet>
  );
}
