import { useLayoutEffect, useMemo, useRef, useState } from "react";
import type { UIEvent } from "react";
import { AssignmentGrade, ClassroomGradeSummaryScore, StudentAverageGrade } from "../../models/grades";
import "../css/GradeSummary.css";

interface GradeSummaryProps {
    assignments: AssignmentGrade[];
    students: StudentAverageGrade[];
    scores: ClassroomGradeSummaryScore[];
}

function GradeSummary({ assignments, students, scores }: GradeSummaryProps) {
    const topScrollbarRef = useRef<HTMLDivElement>(null);
    const tableWrapRef = useRef<HTMLDivElement>(null);
    const tableRef = useRef<HTMLTableElement>(null);
    const [tableWidth, setTableWidth] = useState(0);
    const [hasHorizontalOverflow, setHasHorizontalOverflow] = useState(false);

    const scoreByAssignmentAndStudent = useMemo(() => new Map<string, number>(
        scores.map(score => [`${score.assignment_id}:${score.student_id}`, score.score] as const),
    ), [scores]);

    useLayoutEffect(() => {
        const tableWrap = tableWrapRef.current;
        const table = tableRef.current;
        if (!tableWrap || !table) return;

        const updateDimensions = () => {
            setTableWidth(table.scrollWidth);
            setHasHorizontalOverflow(table.scrollWidth > tableWrap.clientWidth + 1);
        };
        updateDimensions();

        const observer = new ResizeObserver(updateDimensions);
        observer.observe(tableWrap);
        observer.observe(table);
        return () => observer.disconnect();
    }, [assignments, students]);

    const syncTableScroll = (event: UIEvent<HTMLDivElement>) => {
        if (tableWrapRef.current) tableWrapRef.current.scrollLeft = event.currentTarget.scrollLeft;
    };

    const syncTopScrollbar = (event: UIEvent<HTMLDivElement>) => {
        if (topScrollbarRef.current) topScrollbarRef.current.scrollLeft = event.currentTarget.scrollLeft;
    };

    const assignmentMaximum = (assignment: AssignmentGrade) =>
        assignment.questions.reduce((sum, question) => sum + question.max_points, 0);

    const studentAssignmentScore = (studentId: string, assignmentId: string) =>
        scoreByAssignmentAndStudent.get(`${assignmentId}:${studentId}`) ?? 0;

    return (
        <section className="grade-summary" aria-label="Grade summary">
            <h2>Grade Summary</h2>
            {hasHorizontalOverflow &&
                <div
                    className="grade-summary-top-scrollbar"
                    ref={topScrollbarRef}
                    onScroll={syncTableScroll}
                    role="region"
                    aria-label="Scroll grade summary horizontally"
                    tabIndex={0}
                >
                    <div style={{ width: tableWidth, height: 1 }} />
                </div>
            }
            <div className="grade-summary-table-wrap" ref={tableWrapRef} onScroll={syncTopScrollbar}>
                <table className="grade-summary-table" ref={tableRef}>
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
