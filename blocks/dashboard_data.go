package blocks

// Sample data for the Dashboard block. The document rows and chart points come
// from the official shadcn/ui dashboard-01 block sample data.

type dashboardChartPoint struct {
	date    string
	desktop float64
	mobile  float64
}

func dashboardDefaultStats() []StatCardProps {
	return []StatCardProps{
		{
			Label:       "Total Revenue",
			Value:       "$1,250.00",
			Trend:       "+12.5%",
			Description: "Trending up this month · Visitors for the last 6 months",
			Icon:        dashboardTrendingUpIcon(),
		},
		{
			Label:       "New Customers",
			Value:       "1,234",
			Trend:       "-20%",
			Description: "Down 20% this period · Acquisition needs attention",
			Icon:        dashboardTrendingDownIcon(),
		},
		{
			Label:       "Active Accounts",
			Value:       "45,678",
			Trend:       "+12.5%",
			Description: "Strong user retention · Engagement exceed targets",
			Icon:        dashboardTrendingUpIcon(),
		},
		{
			Label:       "Growth Rate",
			Value:       "4.5%",
			Trend:       "+4.5%",
			Description: "Steady performance increase · Meets growth projections",
			Icon:        dashboardTrendingUpIcon(),
		},
	}
}

func dashboardDefaultNavMain() []NavItem {
	return []NavItem{
		{Title: "Dashboard", Href: "#", Icon: dashboardGridIcon(), Active: true},
		{Title: "Lifecycle", Href: "#", Icon: dashboardLifecycleIcon()},
		{Title: "Analytics", Href: "#", Icon: sidebarChartIcon()},
		{Title: "Projects", Href: "#", Icon: sidebarFolderIcon()},
		{Title: "Team", Href: "#", Icon: dashboardUsersIcon()},
	}
}

func dashboardDefaultNavDocs() []NavItem {
	return []NavItem{
		{Title: "Data Library", Href: "#", Icon: dashboardDatabaseIcon()},
		{Title: "Reports", Href: "#", Icon: dashboardReportIcon()},
		{Title: "Word Assistant", Href: "#", Icon: dashboardWordIcon()},
	}
}

func dashboardDefaultNavSecondary() []NavItem {
	return []NavItem{
		{Title: "Settings", Href: "#", Icon: sidebarSettingsIcon()},
		{Title: "Get Help", Href: "#", Icon: dashboardHelpIcon()},
		{Title: "Search", Href: "#", Icon: sidebarSearchIcon()},
	}
}

func dashboardChartPoints() []dashboardChartPoint {
	point := func(date string, desktop, mobile float64) dashboardChartPoint {
		return dashboardChartPoint{date: date, desktop: desktop, mobile: mobile}
	}
	return []dashboardChartPoint{
		point("2024-04-01", 222, 150),
		point("2024-04-02", 97, 180),
		point("2024-04-03", 167, 120),
		point("2024-04-04", 242, 260),
		point("2024-04-05", 373, 290),
		point("2024-04-06", 301, 340),
		point("2024-04-07", 245, 180),
		point("2024-04-08", 409, 320),
		point("2024-04-09", 59, 110),
		point("2024-04-10", 261, 190),
		point("2024-04-11", 327, 350),
		point("2024-04-12", 292, 210),
		point("2024-04-13", 342, 380),
		point("2024-04-14", 137, 220),
		point("2024-04-15", 120, 170),
		point("2024-04-16", 138, 190),
		point("2024-04-17", 446, 360),
		point("2024-04-18", 364, 410),
		point("2024-04-19", 243, 180),
		point("2024-04-20", 89, 150),
		point("2024-04-21", 137, 200),
		point("2024-04-22", 224, 170),
		point("2024-04-23", 138, 230),
		point("2024-04-24", 387, 290),
		point("2024-04-25", 215, 250),
		point("2024-04-26", 75, 130),
		point("2024-04-27", 383, 420),
		point("2024-04-28", 122, 180),
		point("2024-04-29", 315, 240),
		point("2024-04-30", 454, 380),
		point("2024-05-01", 165, 220),
		point("2024-05-02", 293, 310),
		point("2024-05-03", 247, 190),
		point("2024-05-04", 385, 420),
		point("2024-05-05", 481, 390),
		point("2024-05-06", 498, 520),
		point("2024-05-07", 388, 300),
		point("2024-05-08", 149, 210),
		point("2024-05-09", 227, 180),
		point("2024-05-10", 293, 330),
		point("2024-05-11", 335, 270),
		point("2024-05-12", 197, 240),
		point("2024-05-13", 197, 160),
		point("2024-05-14", 448, 490),
		point("2024-05-15", 473, 380),
		point("2024-05-16", 338, 400),
		point("2024-05-17", 499, 420),
		point("2024-05-18", 315, 350),
		point("2024-05-19", 235, 180),
		point("2024-05-20", 177, 230),
		point("2024-05-21", 82, 140),
		point("2024-05-22", 81, 120),
		point("2024-05-23", 252, 290),
		point("2024-05-24", 294, 220),
		point("2024-05-25", 201, 250),
		point("2024-05-26", 213, 170),
		point("2024-05-27", 420, 460),
		point("2024-05-28", 233, 190),
		point("2024-05-29", 78, 130),
		point("2024-05-30", 340, 280),
		point("2024-05-31", 178, 230),
		point("2024-06-01", 178, 200),
		point("2024-06-02", 470, 410),
		point("2024-06-03", 103, 160),
		point("2024-06-04", 439, 380),
		point("2024-06-05", 88, 140),
		point("2024-06-06", 294, 250),
		point("2024-06-07", 323, 370),
		point("2024-06-08", 385, 320),
		point("2024-06-09", 438, 480),
		point("2024-06-10", 155, 200),
		point("2024-06-11", 92, 150),
		point("2024-06-12", 492, 420),
		point("2024-06-13", 81, 130),
		point("2024-06-14", 426, 380),
		point("2024-06-15", 307, 350),
		point("2024-06-16", 371, 310),
		point("2024-06-17", 475, 520),
		point("2024-06-18", 107, 170),
		point("2024-06-19", 341, 290),
		point("2024-06-20", 408, 450),
		point("2024-06-21", 169, 210),
		point("2024-06-22", 317, 270),
		point("2024-06-23", 480, 530),
		point("2024-06-24", 132, 180),
		point("2024-06-25", 141, 190),
		point("2024-06-26", 434, 380),
		point("2024-06-27", 448, 490),
		point("2024-06-28", 149, 200),
		point("2024-06-29", 103, 160),
		point("2024-06-30", 446, 400),
	}
}

func dashboardDefaultTasks() []DashboardTask {
	task := func(id int, header, typ, status, target, limit, reviewer string) DashboardTask {
		return DashboardTask{
			ID:       id,
			Header:   header,
			Type:     typ,
			Status:   status,
			Target:   target,
			Limit:    limit,
			Reviewer: reviewer,
		}
	}
	return []DashboardTask{
		task(1, "Cover page", "Cover page", "In Process", "18", "5", "Eddie Lake"),
		task(2, "Table of contents", "Table of contents", "Done", "29", "24", "Eddie Lake"),
		task(3, "Executive summary", "Narrative", "Done", "10", "13", "Eddie Lake"),
		task(4, "Technical approach", "Narrative", "Done", "27", "23", "Jamik Tashpulatov"),
		task(5, "Design", "Narrative", "In Process", "2", "16", "Jamik Tashpulatov"),
		task(6, "Capabilities", "Narrative", "In Process", "20", "8", "Jamik Tashpulatov"),
		task(7, "Integration with existing systems", "Narrative", "In Process", "19", "21", "Jamik Tashpulatov"),
		task(8, "Innovation and Advantages", "Narrative", "Done", "25", "26", "Assign reviewer"),
		task(9, "Overview of EMR's Innovative Solutions", "Technical content", "Done", "7", "23", "Assign reviewer"),
		task(10, "Advanced Algorithms and Machine Learning", "Narrative", "Done", "30", "28", "Assign reviewer"),
		task(11, "Adaptive Communication Protocols", "Narrative", "Done", "9", "31", "Assign reviewer"),
		task(12, "Advantages Over Current Technologies", "Narrative", "Done", "12", "0", "Assign reviewer"),
		task(13, "Past Performance", "Narrative", "Done", "22", "33", "Assign reviewer"),
		task(14, "Customer Feedback and Satisfaction Levels", "Narrative", "Done", "15", "34", "Assign reviewer"),
		task(15, "Implementation Challenges and Solutions", "Narrative", "Done", "3", "35", "Assign reviewer"),
		task(16, "Security Measures and Data Protection Policies", "Narrative", "In Process", "6", "36", "Assign reviewer"),
		task(17, "Scalability and Future Proofing", "Narrative", "Done", "4", "37", "Assign reviewer"),
		task(18, "Cost-Benefit Analysis", "Plain language", "Done", "14", "38", "Assign reviewer"),
		task(19, "User Training and Onboarding Experience", "Narrative", "Done", "17", "39", "Assign reviewer"),
		task(20, "Future Development Roadmap", "Narrative", "Done", "11", "40", "Assign reviewer"),
		task(21, "System Architecture Overview", "Technical content", "In Process", "24", "18", "Maya Johnson"),
		task(22, "Risk Management Plan", "Narrative", "Done", "15", "22", "Carlos Rodriguez"),
		task(23, "Compliance Documentation", "Legal", "In Process", "31", "27", "Sarah Chen"),
		task(24, "API Documentation", "Technical content", "Done", "8", "12", "Raj Patel"),
		task(25, "User Interface Mockups", "Visual", "In Process", "19", "25", "Leila Ahmadi"),
		task(26, "Database Schema", "Technical content", "Done", "22", "20", "Thomas Wilson"),
		task(27, "Testing Methodology", "Technical content", "In Process", "17", "14", "Assign reviewer"),
		task(28, "Deployment Strategy", "Narrative", "Done", "26", "30", "Eddie Lake"),
		task(29, "Budget Breakdown", "Financial", "In Process", "13", "16", "Jamik Tashpulatov"),
		task(30, "Market Analysis", "Research", "Done", "29", "32", "Sophia Martinez"),
		task(31, "Competitor Comparison", "Research", "In Process", "21", "19", "Assign reviewer"),
		task(32, "Maintenance Plan", "Technical content", "Done", "16", "23", "Alex Thompson"),
		task(33, "User Personas", "Research", "In Process", "27", "24", "Nina Patel"),
		task(34, "Accessibility Compliance", "Legal", "Done", "18", "21", "Assign reviewer"),
		task(35, "Performance Metrics", "Technical content", "In Process", "23", "26", "David Kim"),
		task(36, "Disaster Recovery Plan", "Technical content", "Done", "14", "17", "Jamik Tashpulatov"),
		task(37, "Third-party Integrations", "Technical content", "In Process", "25", "28", "Eddie Lake"),
		task(38, "User Feedback Summary", "Research", "Done", "20", "15", "Assign reviewer"),
		task(39, "Localization Strategy", "Narrative", "In Process", "12", "19", "Maria Garcia"),
		task(40, "Mobile Compatibility", "Technical content", "Done", "28", "31", "James Wilson"),
		task(41, "Data Migration Plan", "Technical content", "In Process", "19", "22", "Assign reviewer"),
		task(42, "Quality Assurance Protocols", "Technical content", "Done", "30", "33", "Priya Singh"),
		task(43, "Stakeholder Analysis", "Research", "In Process", "11", "14", "Eddie Lake"),
		task(44, "Environmental Impact Assessment", "Research", "Done", "24", "27", "Assign reviewer"),
		task(45, "Intellectual Property Rights", "Legal", "In Process", "17", "20", "Sarah Johnson"),
		task(46, "Customer Support Framework", "Narrative", "Done", "22", "25", "Jamik Tashpulatov"),
		task(47, "Version Control Strategy", "Technical content", "In Process", "15", "18", "Assign reviewer"),
		task(48, "Continuous Integration Pipeline", "Technical content", "Done", "26", "29", "Michael Chen"),
		task(49, "Regulatory Compliance", "Legal", "In Process", "13", "16", "Assign reviewer"),
		task(50, "User Authentication System", "Technical content", "Done", "28", "31", "Eddie Lake"),
		task(51, "Data Analytics Framework", "Technical content", "In Process", "21", "24", "Jamik Tashpulatov"),
		task(52, "Cloud Infrastructure", "Technical content", "Done", "16", "19", "Assign reviewer"),
		task(53, "Network Security Measures", "Technical content", "In Process", "29", "32", "Lisa Wong"),
		task(54, "Project Timeline", "Planning", "Done", "14", "17", "Eddie Lake"),
		task(55, "Resource Allocation", "Planning", "In Process", "27", "30", "Assign reviewer"),
		task(56, "Team Structure and Roles", "Planning", "Done", "20", "23", "Jamik Tashpulatov"),
		task(57, "Communication Protocols", "Planning", "In Process", "15", "18", "Assign reviewer"),
		task(58, "Success Metrics", "Planning", "Done", "30", "33", "Eddie Lake"),
		task(59, "Internationalization Support", "Technical content", "In Process", "23", "26", "Jamik Tashpulatov"),
		task(60, "Backup and Recovery Procedures", "Technical content", "Done", "18", "21", "Assign reviewer"),
		task(61, "Monitoring and Alerting System", "Technical content", "In Process", "25", "28", "Daniel Park"),
		task(62, "Code Review Guidelines", "Technical content", "Done", "12", "15", "Eddie Lake"),
		task(63, "Documentation Standards", "Technical content", "In Process", "27", "30", "Jamik Tashpulatov"),
		task(64, "Release Management Process", "Planning", "Done", "22", "25", "Assign reviewer"),
		task(65, "Feature Prioritization Matrix", "Planning", "In Process", "19", "22", "Emma Davis"),
		task(66, "Technical Debt Assessment", "Technical content", "Done", "24", "27", "Eddie Lake"),
		task(67, "Capacity Planning", "Planning", "In Process", "21", "24", "Jamik Tashpulatov"),
		task(68, "Service Level Agreements", "Legal", "Done", "26", "29", "Assign reviewer"),
	}
}
