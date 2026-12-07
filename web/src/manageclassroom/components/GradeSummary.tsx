import { useEffect, useState } from "react";
import fetchWithAuth from "../../utils/fetcher";
import { AssignmentGrade, QuestionGradesResponse, StudentAverageGrade } from "../../models/grades";
import "../css/GradeSummary.css";

interface GradeSummaryProps {
    classroomId: string;
    assignments: AssignmentGrade[];
    students: StudentAverageGrade[];
    active: boolean;
}

type AssignmentScores = Record<string, Record<string, number>>;

function GradeSummary({ classroomId, assignments, students, active }: GradeSummaryProps) {
    const [scores, setScores] = useState<AssignmentScores>({});
    const [loading, setLoading] = useState(false);
    const [errorMessage, setErrorMessage] = useState("");

    useEffect(() => {
        if (!active) return;

        const controller = new AbortController();
        const loadScores = async () => {
            setLoading(true);
            setErrorMessage("");
            try {
                const questions = assignments.flatMap(assignment =>
                    assignment.questions.map(question => ({ assignmentId: assignment.assignment_id, questionId: question.question_id }))
                );
                const responses = await Promise.all(questions.map(async question => {
                    const response = await fetchWithAuth(
                        `/api/classroom/${classroomId}/question/${question.questionId}/grades`,
                        { signal: controller.signal },
                    );
                    if (!response.ok) throw new Error(await response.text());
                    return {
                        assignmentId: question.assignmentId,
                        grades: await response.json() as QuestionGradesResponse,
                    };
                }));

                const nextScores: AssignmentScores = {};
                for (const { assignmentId, grades } of responses) {
                    const assignmentScores = nextScores[assignmentId] ?? (nextScores[assignmentId] = {});
                    for (const grade of grades.grades) {
                        assignmentScores[grade.student_id] = (assignmentScores[grade.student_id] ?? 0) + grade.score;
                    }
                }
                setScores(nextScores);
            } catch (error) {
                if (!controller.signal.aborted) {
                    setErrorMessage(error instanceof Error ? error.message : "Could not load grade summary");
                }
            } finally {
                if (!controller.signal.aborted) setLoading(false);
            }
        };

        void loadScores();
        return () => controller.abort();
    }, [active, assignments, classroomId]);

    const assignmentMaximum = (assignment: AssignmentGrade) =>
        assignment.questions.reduce((sum, question) => sum + question.max_points, 0);

    const studentAssignmentScore = (studentId: string, assignmentId: string) =>
        scores[assignmentId]?.[studentId] ?? 0;

    if (loading) return <div className="grade-summary-message">Loading grade summary…</div>;
    if (errorMessage) return <div className="error">{errorMessage}</div>;

    return (
        <section className="grade-summary" aria-label="Grade summary">
            <h2>Grade Summary</h2>
            <div className="grade-summary-table-wrap">
                <table className="grade-summary-table">
                    <thead>
                        <tr>
                            <th scope="col">Student</th>
                            {assignments.map((assignment, index) => (
                                <th scope="col" key={assignment.assignment_id}>{String(index + 1).padStart(2, "0")}</th>
                            ))}
                            <th scope="col">Total</th>
                        </tr>
                    </thead>
                    <tbody>
                        {students.map(student => {
                            const total = assignments.reduce(
                                (sum, assignment) => sum + studentAssignmentScore(student.student_id, assignment.assignment_id),
                                0,
                            );
                            return (
                                <tr key={student.student_id}>
                                    <th scope="row">{student.student_name}</th>
                                    {assignments.map(assignment => (
                                        <td key={assignment.assignment_id}>
                                            {studentAssignmentScore(student.student_id, assignment.assignment_id)}
                                        </td>
                                    ))}
                                    <td className="grade-summary-total">{total}</td>
                                </tr>
                            );
                        })}
                    </tbody>
                    <tfoot>
                        <tr>
                            <th scope="row">Max points</th>
                            {assignments.map(assignment => (
                                <td key={assignment.assignment_id}>{assignmentMaximum(assignment)}</td>
                            ))}
                            <td className="grade-summary-total">
                                {assignments.reduce((sum, assignment) => sum + assignmentMaximum(assignment), 0)}
                            </td>
                        </tr>
                    </tfoot>
                </table>
            </div>
        </section>
    );
}

export default GradeSummary;
